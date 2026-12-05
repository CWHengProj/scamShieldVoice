package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hackathon/scamshield-whatsapp/internal/model"
	"github.com/hackathon/scamshield-whatsapp/internal/newsmaker"
	"github.com/hackathon/scamshield-whatsapp/internal/store"
)

type stubRepo struct {
	bulletins []model.Bulletin
	clip      model.AudioClip
	clipErr   error
}

func (s *stubRepo) Migrate(context.Context) error { return nil }
func (s *stubRepo) ExistsBySourceGUID(context.Context, string) (bool, error) {
	return false, nil
}
func (s *stubRepo) CreateBulletinWithClips(context.Context, model.Bulletin, []model.AudioClip) (int64, error) {
	return 1, nil
}
func (s *stubRepo) ListBulletins(_ context.Context, page, limit int) (model.PaginatedBulletins, error) {
	return model.PaginatedBulletins{
		Items:      s.bulletins,
		Page:       page,
		Limit:      limit,
		TotalItems: len(s.bulletins),
		TotalPages: 1,
	}, nil
}
func (s *stubRepo) GetAudioClip(context.Context, int64, model.Persona, model.Tone) (model.AudioClip, error) {
	if s.clipErr != nil {
		return model.AudioClip{}, s.clipErr
	}
	return s.clip, nil
}

type stubObjects struct {
	payload []byte
}

func (s *stubObjects) EnsureBucket(context.Context) error { return nil }
func (s *stubObjects) PutAudio(context.Context, string, []byte, string) error {
	return nil
}
func (s *stubObjects) GetAudio(context.Context, string) (io.ReadCloser, string, int64, error) {
	return io.NopCloser(bytes.NewReader(s.payload)), "audio/wav", int64(len(s.payload)), nil
}

type stubMaker struct{}

func (s *stubMaker) RunOnce(context.Context) newsmaker.RunSummary {
	return newsmaker.RunSummary{Fetched: 1, Created: 1}
}

func TestBulletinsAndAudioEndpoints(t *testing.T) {
	repo := &stubRepo{
		bulletins: []model.Bulletin{
			{
				ID:          1,
				Title:       "Fake Job Scam Alert",
				ScamType:    "Job Scam",
				Summary:     "Beware of easy money tasks.",
				PublishedAt: time.Now().UTC(),
			},
		},
		clip: model.AudioClip{
			ID:        10,
			Persona:   model.PersonaChineseUncle,
			Tone:      model.ToneUrgent,
			ObjectKey: "bulletins/abc/chinese_uncle_urgent.wav",
			MimeType:  "audio/wav",
		},
	}
	objs := &stubObjects{payload: []byte("RIFFmockwavdata")}
	handler := NewRouter(repo, objs, &stubMaker{}, "http://localhost:4200")

	// 1. Paginated bulletins
	req := httptest.NewRequest(http.MethodGet, "/api/bulletins?page=1&limit=4", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var paginated model.PaginatedBulletins
	if err := json.Unmarshal(rec.Body.Bytes(), &paginated); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(paginated.Items) != 1 || paginated.Page != 1 {
		t.Fatalf("unexpected paginated body: %+v", paginated)
	}

	// 2. Audio proxy stream
	audioReq := httptest.NewRequest(http.MethodGet, "/api/bulletins/1/audio?persona=chinese_uncle&tone=urgent", nil)
	audioRec := httptest.NewRecorder()
	handler.ServeHTTP(audioRec, audioReq)
	if audioRec.Code != http.StatusOK {
		t.Fatalf("expected 200 audio stream, got %d", audioRec.Code)
	}
	if audioRec.Header().Get("Content-Type") != "audio/wav" {
		t.Fatalf("expected audio/wav, got %q", audioRec.Header().Get("Content-Type"))
	}
	if audioRec.Body.String() != "RIFFmockwavdata" {
		t.Fatalf("unexpected audio payload: %q", audioRec.Body.String())
	}

	// 3. Invalid persona returns 400
	badReq := httptest.NewRequest(http.MethodGet, "/api/bulletins/1/audio?persona=unknown&tone=urgent", nil)
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid persona, got %d", badRec.Code)
	}

	// 4. Missing clip returns 404
	repo.clipErr = store.ErrNotFound
	nfReq := httptest.NewRequest(http.MethodGet, "/api/bulletins/99/audio?persona=chinese_uncle&tone=urgent", nil)
	nfRec := httptest.NewRecorder()
	handler.ServeHTTP(nfRec, nfReq)
	if nfRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", nfRec.Code)
	}
}
