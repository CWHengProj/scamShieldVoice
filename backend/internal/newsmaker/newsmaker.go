package newsmaker

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/hackathon/scamshield-whatsapp/internal/gemini"
	"github.com/hackathon/scamshield-whatsapp/internal/model"
	"github.com/hackathon/scamshield-whatsapp/internal/store"
)

// RunSummary reports the outcome of one NewsMaker ingestion pass.
type RunSummary struct {
	Fetched   int      `json:"fetched"`
	Created   int      `json:"created"`
	Skipped   int      `json:"skipped"`
	Errors    []string `json:"errors,omitempty"`
	StartedAt string   `json:"started_at"`
	EndedAt   string   `json:"ended_at"`
}

// Service orchestrates periodic ScamShield bulletin ingestion and 12-clip audio generation.
type Service struct {
	repo         store.BulletinRepository
	objects      store.AudioObjectStore
	fetcher      FeedFetcher
	synth        gemini.Synthesizer
	interval     time.Duration
	initialLimit int
	runOnBoot    bool
	mu           sync.Mutex
}

// NewService constructs a NewsMaker scheduler/runner.
func NewService(
	repo store.BulletinRepository,
	objects store.AudioObjectStore,
	fetcher FeedFetcher,
	synth gemini.Synthesizer,
	interval time.Duration,
	initialLimit int,
	runOnBoot bool,
) *Service {
	if interval <= 0 {
		interval = 23 * time.Hour
	}
	return &Service{
		repo:         repo,
		objects:      objects,
		fetcher:      fetcher,
		synth:        synth,
		interval:     interval,
		initialLimit: initialLimit,
		runOnBoot:    runOnBoot,
	}
}

// Start runs the optional initial ingestion and then schedules RunOnce every 23 hours until ctx cancels.
func (s *Service) Start(ctx context.Context) {
	if s.runOnBoot {
		summary := s.RunOnce(ctx)
		log.Printf("[newsmaker] initial run complete: fetched=%d created=%d skipped=%d errors=%d",
			summary.Fetched, summary.Created, summary.Skipped, len(summary.Errors))
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("[newsmaker] scheduler stopping: %v", ctx.Err())
			return
		case <-ticker.C:
			summary := s.RunOnce(ctx)
			log.Printf("[newsmaker] scheduled run complete: fetched=%d created=%d skipped=%d errors=%d",
				summary.Fetched, summary.Created, summary.Skipped, len(summary.Errors))
		}
	}
}

// RunOnce fetches ScamShield bulletins, digests new items via Gemini, synthesizes 12 audio clips,
// uploads them to S3, and persists metadata to PostgreSQL.
func (s *Service) RunOnce(ctx context.Context) RunSummary {
	s.mu.Lock()
	defer s.mu.Unlock()

	started := time.Now().UTC()
	summary := RunSummary{
		StartedAt: started.Format(time.RFC3339),
	}

	items, err := s.fetcher.Fetch(ctx, s.initialLimit)
	if err != nil {
		summary.Errors = append(summary.Errors, fmt.Sprintf("fetch feed: %v", err))
		summary.EndedAt = time.Now().UTC().Format(time.RFC3339)
		return summary
	}
	summary.Fetched = len(items)

	for _, item := range items {
		exists, err := s.repo.ExistsBySourceGUID(ctx, item.GUID)
		if err != nil {
			summary.Errors = append(summary.Errors, fmt.Sprintf("check guid %s: %v", item.GUID, err))
			continue
		}
		if exists {
			summary.Skipped++
			continue
		}

		if err := s.ingestItem(ctx, item); err != nil {
			summary.Errors = append(summary.Errors, fmt.Sprintf("ingest %s: %v", item.Title, err))
			continue
		}
		summary.Created++
	}

	summary.EndedAt = time.Now().UTC().Format(time.RFC3339)
	return summary
}

func (s *Service) ingestItem(ctx context.Context, item FeedItem) error {
	posterBytes, posterMime, err := s.fetcher.DownloadPoster(ctx, item.PosterURL)
	if err != nil {
		// Continue with RSS title/description if poster download fails transiently.
		log.Printf("[newsmaker] poster download warning (%s): %v", item.PosterURL, err)
		posterBytes = nil
		posterMime = ""
	}

	digested, err := s.synth.DigestBulletin(ctx, item.Title, item.Description, posterBytes, posterMime)
	if err != nil {
		return fmt.Errorf("digest bulletin: %w", err)
	}

	slug := shortHash(item.GUID)
	personas := model.AllPersonas()
	tones := model.AllTones()
	clips := make([]model.AudioClip, 0, len(personas)*len(tones))

	for _, persona := range personas {
		for _, tone := range tones {
			script := digested.Scripts[model.ScriptKey(persona.ID, tone)]
			audioBytes, durationSec, audioSource, err := s.synth.SynthesizeVoice(ctx, persona, tone, script)
			if err != nil {
				return fmt.Errorf("synthesize %s/%s: %w", persona.ID, tone, err)
			}

			objectKey := fmt.Sprintf("bulletins/%s/%s_%s.wav", slug, persona.ID, tone)
			if err := s.objects.PutAudio(ctx, objectKey, audioBytes, "audio/wav"); err != nil {
				return fmt.Errorf("upload %s: %w", objectKey, err)
			}

			clips = append(clips, model.AudioClip{
				Persona:     persona.ID,
				Tone:        tone,
				Script:      script,
				ObjectKey:   objectKey,
				MimeType:    "audio/wav",
				AudioSource: audioSource,
				DurationSec: durationSec,
			})
		}
	}

	bulletin := model.Bulletin{
		SourceGUID:  item.GUID,
		Title:       digested.Title,
		ScamType:    digested.ScamType,
		Summary:     digested.Summary,
		SafetyTips:  digested.SafetyTips,
		SourceURL:   item.SourceURL,
		PosterURL:   item.PosterURL,
		PublishedAt: item.PublishedAt,
	}

	if _, err := s.repo.CreateBulletinWithClips(ctx, bulletin, clips); err != nil {
		return fmt.Errorf("save bulletin: %w", err)
	}
	return nil
}

func shortHash(v string) string {
	sum := sha1.Sum([]byte(v))
	return hex.EncodeToString(sum[:8])
}
