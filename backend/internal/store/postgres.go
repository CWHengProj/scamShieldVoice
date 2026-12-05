package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/hackathon/scamshield-whatsapp/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BulletinRepository defines persistence operations for bulletins and audio clip metadata.
type BulletinRepository interface {
	Migrate(ctx context.Context) error
	ExistsBySourceGUID(ctx context.Context, sourceGUID string) (bool, error)
	CreateBulletinWithClips(ctx context.Context, bulletin model.Bulletin, clips []model.AudioClip) (int64, error)
	ListBulletins(ctx context.Context, page, limit int) (model.PaginatedBulletins, error)
	GetAudioClip(ctx context.Context, bulletinID int64, persona model.Persona, tone model.Tone) (model.AudioClip, error)
}

// PostgresStore implements BulletinRepository against PostgreSQL.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore connects to PostgreSQL and verifies connectivity.
func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &PostgresStore{pool: pool}, nil
}

// Close closes the underlying connection pool.
func (s *PostgresStore) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}

// Migrate creates the required tables and indexes if they do not exist.
func (s *PostgresStore) Migrate(ctx context.Context) error {
	const ddl = `
CREATE TABLE IF NOT EXISTS bulletins (
	id BIGSERIAL PRIMARY KEY,
	source_guid TEXT NOT NULL UNIQUE,
	title TEXT NOT NULL,
	scam_type TEXT NOT NULL,
	summary TEXT NOT NULL,
	safety_tips JSONB NOT NULL DEFAULT '[]'::jsonb,
	source_url TEXT NOT NULL,
	poster_url TEXT NOT NULL,
	published_at TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS audio_clips (
	id BIGSERIAL PRIMARY KEY,
	bulletin_id BIGINT NOT NULL REFERENCES bulletins(id) ON DELETE CASCADE,
	persona TEXT NOT NULL,
	tone TEXT NOT NULL,
	script TEXT NOT NULL,
	object_key TEXT NOT NULL UNIQUE,
	mime_type TEXT NOT NULL DEFAULT 'audio/wav',
	audio_source TEXT NOT NULL DEFAULT 'gemini',
	duration_sec DOUBLE PRECISION NOT NULL DEFAULT 0,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	UNIQUE (bulletin_id, persona, tone)
);

CREATE INDEX IF NOT EXISTS idx_bulletins_published_at ON bulletins (published_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_audio_clips_bulletin ON audio_clips (bulletin_id);
`
	if _, err := s.pool.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}

// ExistsBySourceGUID reports whether a bulletin with the given GUID has already been ingested.
func (s *PostgresStore) ExistsBySourceGUID(ctx context.Context, sourceGUID string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM bulletins WHERE source_guid = $1)`, sourceGUID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check source_guid: %w", err)
	}
	return exists, nil
}

// CreateBulletinWithClips inserts a bulletin and its audio clips atomically.
func (s *PostgresStore) CreateBulletinWithClips(ctx context.Context, bulletin model.Bulletin, clips []model.AudioClip) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tipsJSON, err := json.Marshal(bulletin.SafetyTips)
	if err != nil {
		return 0, fmt.Errorf("marshal safety tips: %w", err)
	}

	var bulletinID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO bulletins (source_guid, title, scam_type, summary, safety_tips, source_url, poster_url, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`,
		bulletin.SourceGUID,
		bulletin.Title,
		bulletin.ScamType,
		bulletin.Summary,
		tipsJSON,
		bulletin.SourceURL,
		bulletin.PosterURL,
		bulletin.PublishedAt,
	).Scan(&bulletinID)
	if err != nil {
		return 0, fmt.Errorf("insert bulletin: %w", err)
	}

	for _, clip := range clips {
		_, err := tx.Exec(ctx, `
			INSERT INTO audio_clips (bulletin_id, persona, tone, script, object_key, mime_type, audio_source, duration_sec)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`,
			bulletinID,
			string(clip.Persona),
			string(clip.Tone),
			clip.Script,
			clip.ObjectKey,
			clip.MimeType,
			clip.AudioSource,
			clip.DurationSec,
		)
		if err != nil {
			return 0, fmt.Errorf("insert audio clip (%s/%s): %w", clip.Persona, clip.Tone, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit bulletin tx: %w", err)
	}
	return bulletinID, nil
}

// ListBulletins returns a page of bulletins ordered newest first, including their audio clips.
func (s *PostgresStore) ListBulletins(ctx context.Context, page, limit int) (model.PaginatedBulletins, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 5
	}

	var totalItems int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM bulletins`).Scan(&totalItems); err != nil {
		return model.PaginatedBulletins{}, fmt.Errorf("count bulletins: %w", err)
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	offset := (page - 1) * limit
	rows, err := s.pool.Query(ctx, `
		SELECT id, source_guid, title, scam_type, summary, safety_tips, source_url, poster_url, published_at, created_at
		FROM bulletins
		ORDER BY published_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return model.PaginatedBulletins{}, fmt.Errorf("query bulletins: %w", err)
	}
	defer rows.Close()

	bulletins := make([]model.Bulletin, 0, limit)
	ids := make([]int64, 0, limit)
	indexByID := make(map[int64]int, limit)

	for rows.Next() {
		var b model.Bulletin
		var tipsRaw []byte
		if err := rows.Scan(
			&b.ID,
			&b.SourceGUID,
			&b.Title,
			&b.ScamType,
			&b.Summary,
			&tipsRaw,
			&b.SourceURL,
			&b.PosterURL,
			&b.PublishedAt,
			&b.CreatedAt,
		); err != nil {
			return model.PaginatedBulletins{}, fmt.Errorf("scan bulletin: %w", err)
		}
		if err := json.Unmarshal(tipsRaw, &b.SafetyTips); err != nil {
			b.SafetyTips = []string{}
		}
		b.AudioClips = []model.AudioClip{}
		indexByID[b.ID] = len(bulletins)
		bulletins = append(bulletins, b)
		ids = append(ids, b.ID)
	}
	if err := rows.Err(); err != nil {
		return model.PaginatedBulletins{}, fmt.Errorf("iterate bulletins: %w", err)
	}

	if len(ids) > 0 {
		clipRows, err := s.pool.Query(ctx, `
			SELECT id, bulletin_id, persona, tone, script, object_key, mime_type, audio_source, duration_sec, created_at
			FROM audio_clips
			WHERE bulletin_id = ANY($1)
			ORDER BY bulletin_id, persona, tone
		`, ids)
		if err != nil {
			return model.PaginatedBulletins{}, fmt.Errorf("query audio clips: %w", err)
		}
		defer clipRows.Close()

		for clipRows.Next() {
			var c model.AudioClip
			var personaStr, toneStr string
			if err := clipRows.Scan(
				&c.ID,
				&c.BulletinID,
				&personaStr,
				&toneStr,
				&c.Script,
				&c.ObjectKey,
				&c.MimeType,
				&c.AudioSource,
				&c.DurationSec,
				&c.CreatedAt,
			); err != nil {
				return model.PaginatedBulletins{}, fmt.Errorf("scan audio clip: %w", err)
			}
			c.Persona = model.Persona(personaStr)
			c.Tone = model.Tone(toneStr)
			c.AudioURL = fmt.Sprintf("/api/bulletins/%d/audio?persona=%s&tone=%s", c.BulletinID, c.Persona, c.Tone)
			if idx, ok := indexByID[c.BulletinID]; ok {
				bulletins[idx].AudioClips = append(bulletins[idx].AudioClips, c)
			}
		}
		if err := clipRows.Err(); err != nil {
			return model.PaginatedBulletins{}, fmt.Errorf("iterate audio clips: %w", err)
		}
	}

	return model.PaginatedBulletins{
		Items:      bulletins,
		Page:       page,
		Limit:      limit,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}, nil
}

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("record not found")

// GetAudioClip fetches metadata for a single persona+tone audio clip.
func (s *PostgresStore) GetAudioClip(ctx context.Context, bulletinID int64, persona model.Persona, tone model.Tone) (model.AudioClip, error) {
	var c model.AudioClip
	var personaStr, toneStr string
	err := s.pool.QueryRow(ctx, `
		SELECT id, bulletin_id, persona, tone, script, object_key, mime_type, audio_source, duration_sec, created_at
		FROM audio_clips
		WHERE bulletin_id = $1 AND persona = $2 AND tone = $3
	`, bulletinID, string(persona), string(tone)).Scan(
		&c.ID,
		&c.BulletinID,
		&personaStr,
		&toneStr,
		&c.Script,
		&c.ObjectKey,
		&c.MimeType,
		&c.AudioSource,
		&c.DurationSec,
		&c.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.AudioClip{}, ErrNotFound
		}
		return model.AudioClip{}, fmt.Errorf("query audio clip: %w", err)
	}
	c.Persona = model.Persona(personaStr)
	c.Tone = model.Tone(toneStr)
	c.AudioURL = fmt.Sprintf("/api/bulletins/%d/audio?persona=%s&tone=%s", c.BulletinID, c.Persona, c.Tone)
	return c, nil
}
