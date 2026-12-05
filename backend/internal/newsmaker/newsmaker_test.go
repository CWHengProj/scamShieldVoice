package newsmaker

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/hackathon/scamshield-whatsapp/internal/gemini"
	"github.com/hackathon/scamshield-whatsapp/internal/model"
)

func TestParseRSS(t *testing.T) {
	sample := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel>
<item>
  <title>Monthly Scams Bulletin Issue 11- November 2026 [PDF, 3.8 MB]</title>
  <link>https://isomer-user-content.by.gov.sg/537/sample.pdf</link>
  <guid isPermaLink="false">urn:isomer:resource:443077</guid>
  <description>Scammers recruit individuals through social media.</description>
  <pubDate>Fri, 20 Nov 2026 00:00:00 +0800</pubDate>
</item>
</channel></rss>`)

	items, err := ParseRSS(sample, "https://www.scamshield.gov.sg/resources/scam-bulletins/")
	if err != nil {
		t.Fatalf("ParseRSS returned error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].GUID != "urn:isomer:resource:443077" {
		t.Fatalf("unexpected GUID: %q", items[0].GUID)
	}
	if items[0].PosterURL != "https://isomer-user-content.by.gov.sg/537/sample.pdf" {
		t.Fatalf("unexpected PosterURL: %q", items[0].PosterURL)
	}
}

type mockRepo struct {
	existing  map[string]bool
	bulletins []model.Bulletin
	clips     []model.AudioClip
}

func (m *mockRepo) Migrate(context.Context) error { return nil }
func (m *mockRepo) ExistsBySourceGUID(_ context.Context, guid string) (bool, error) {
	return m.existing[guid], nil
}
func (m *mockRepo) CreateBulletinWithClips(_ context.Context, b model.Bulletin, clips []model.AudioClip) (int64, error) {
	m.existing[b.SourceGUID] = true
	b.ID = int64(len(m.bulletins) + 1)
	m.bulletins = append(m.bulletins, b)
	m.clips = append(m.clips, clips...)
	return b.ID, nil
}
func (m *mockRepo) ListBulletins(context.Context, int, int) (model.PaginatedBulletins, error) {
	return model.PaginatedBulletins{}, nil
}
func (m *mockRepo) GetAudioClip(context.Context, int64, model.Persona, model.Tone) (model.AudioClip, error) {
	return model.AudioClip{}, nil
}

type mockObjects struct {
	uploaded map[string][]byte
}

func (m *mockObjects) EnsureBucket(context.Context) error { return nil }
func (m *mockObjects) PutAudio(_ context.Context, key string, data []byte, _ string) error {
	m.uploaded[key] = data
	return nil
}
func (m *mockObjects) GetAudio(_ context.Context, key string) (io.ReadCloser, string, int64, error) {
	b := m.uploaded[key]
	return io.NopCloser(bytes.NewReader(b)), "audio/wav", int64(len(b)), nil
}

type mockFetcher struct {
	items []FeedItem
}

func (m *mockFetcher) Fetch(context.Context, int) ([]FeedItem, error) { return m.items, nil }
func (m *mockFetcher) DownloadPoster(context.Context, string) ([]byte, string, error) {
	return []byte("%PDF-1.4"), "application/pdf", nil
}

func TestRunOnceGenerates12ClipsPerBulletin(t *testing.T) {
	repo := &mockRepo{existing: map[string]bool{}}
	objs := &mockObjects{uploaded: map[string][]byte{}}
	fetcher := &mockFetcher{
		items: []FeedItem{
			{
				GUID:        "guid-1",
				Title:       "Job Scam Bulletin",
				Description: "Fake task jobs on Telegram",
				PosterURL:   "https://example.com/poster.pdf",
				SourceURL:   "https://www.scamshield.gov.sg/resources/scam-bulletins/",
				PublishedAt: time.Now().UTC(),
			},
		},
	}

	// Empty API key with allowSeedFallback=true tests deterministic digest + WAV generation.
	synth := gemini.NewClient("", "gemini-3.5-flash-lite", "tts", "gemini-2.5-flash-native-audio-preview-12-2025", "gemini-3.8-flash-lite-tts", true)
	svc := NewService(repo, objs, fetcher, synth, 23*time.Hour, 3, true)

	summary := svc.RunOnce(context.Background())
	if summary.Created != 1 || summary.Skipped != 0 || len(summary.Errors) != 0 {
		t.Fatalf("unexpected first run summary: %+v", summary)
	}
	if len(repo.clips) != 12 {
		t.Fatalf("expected 12 clips (6 personas x 2 tones), got %d", len(repo.clips))
	}
	if len(objs.uploaded) != 12 {
		t.Fatalf("expected 12 uploaded audio files, got %d", len(objs.uploaded))
	}
	for _, clip := range repo.clips {
		if !strings.HasPrefix(clip.Script, "Eh, did you hear?") {
			t.Fatalf("expected script to start with 'Eh, did you hear?', got %q", clip.Script)
		}
		if wav := objs.uploaded[clip.ObjectKey]; len(wav) < 44 || string(wav[:4]) != "RIFF" {
			t.Fatalf("expected valid WAV header for %s", clip.ObjectKey)
		}
	}

	// Second run should deduplicate via source_guid.
	second := svc.RunOnce(context.Background())
	if second.Created != 0 || second.Skipped != 1 {
		t.Fatalf("expected deduplication on second run, got %+v", second)
	}
}
