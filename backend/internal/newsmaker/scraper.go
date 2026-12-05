package newsmaker

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// FeedItem represents a single bulletin discovered on ScamShield.
type FeedItem struct {
	GUID        string
	Title       string
	Description string
	PosterURL   string
	SourceURL   string
	PublishedAt time.Time
}

// FeedFetcher fetches ScamShield bulletins and their poster bytes.
type FeedFetcher interface {
	Fetch(ctx context.Context, limit int) ([]FeedItem, error)
	DownloadPoster(ctx context.Context, posterURL string) ([]byte, string, error)
}

// ScamShieldScraper fetches bulletins from ScamShield's RSS feed with HTML and seed fallbacks.
type ScamShieldScraper struct {
	rssURL            string
	pageURL           string
	allowSeedFallback bool
	httpClient        *http.Client
}

// NewScamShieldScraper constructs a scraper for ScamShield bulletins.
func NewScamShieldScraper(rssURL, pageURL string, allowSeedFallback bool) *ScamShieldScraper {
	return &ScamShieldScraper{
		rssURL:            rssURL,
		pageURL:           pageURL,
		allowSeedFallback: allowSeedFallback,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type rssDocument struct {
	Channel struct {
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

// Fetch returns up to limit bulletins (if limit <= 0, returns all parsed items).
func (s *ScamShieldScraper) Fetch(ctx context.Context, limit int) ([]FeedItem, error) {
	items, err := s.fetchRSS(ctx)
	if err == nil && len(items) > 0 {
		return capItems(items, limit), nil
	}

	htmlItems, htmlErr := s.fetchHTMLFallback(ctx)
	if htmlErr == nil && len(htmlItems) > 0 {
		return capItems(htmlItems, limit), nil
	}

	if s.allowSeedFallback {
		return capItems(seedBulletins(), limit), nil
	}

	if err != nil {
		return nil, fmt.Errorf("fetch rss (%v) and html (%v)", err, htmlErr)
	}
	return nil, fmt.Errorf("no bulletins found from ScamShield")
}

func (s *ScamShieldScraper) fetchRSS(ctx context.Context) ([]FeedItem, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.rssURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ScamShield-FamilyVoice-Bot/1.0")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("rss status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	return ParseRSS(body, s.pageURL)
}

// ParseRSS decodes ScamShield RSS XML bytes into normalized FeedItems.
func ParseRSS(data []byte, defaultSourceURL string) ([]FeedItem, error) {
	var doc rssDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("unmarshal rss: %w", err)
	}

	items := make([]FeedItem, 0, len(doc.Channel.Items))
	for _, raw := range doc.Channel.Items {
		guid := strings.TrimSpace(raw.GUID)
		link := strings.TrimSpace(raw.Link)
		if guid == "" {
			guid = link
		}
		if guid == "" {
			continue
		}
		pubAt := parseRSSDate(raw.PubDate)
		items = append(items, FeedItem{
			GUID:        guid,
			Title:       strings.TrimSpace(html.UnescapeString(raw.Title)),
			Description: strings.TrimSpace(html.UnescapeString(raw.Description)),
			PosterURL:   link,
			SourceURL:   defaultSourceURL,
			PublishedAt: pubAt,
		})
	}
	return items, nil
}

var pdfHrefRegex = regexp.MustCompile(`href="(https://[^"]+\.(?:pdf|png|jpg|jpeg))"`)

func (s *ScamShieldScraper) fetchHTMLFallback(ctx context.Context) ([]FeedItem, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.pageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ScamShield-FamilyVoice-Bot/1.0")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("html status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}

	matches := pdfHrefRegex.FindAllStringSubmatch(string(body), -1)
	seen := make(map[string]bool)
	items := make([]FeedItem, 0)
	for i, m := range matches {
		if len(m) < 2 || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		items = append(items, FeedItem{
			GUID:        m[1],
			Title:       fmt.Sprintf("ScamShield Bulletin #%d", i+1),
			Description: "Official ScamShield Singapore scam advisory bulletin.",
			PosterURL:   m[1],
			SourceURL:   s.pageURL,
			PublishedAt: time.Now().UTC(),
		})
	}
	return items, nil
}

// DownloadPoster downloads the poster PDF or image (up to 18MB) and detects its MIME type.
func (s *ScamShieldScraper) DownloadPoster(ctx context.Context, posterURL string) ([]byte, string, error) {
	if strings.TrimSpace(posterURL) == "" || strings.HasPrefix(posterURL, "seed://") {
		return nil, "", nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, posterURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "ScamShield-FamilyVoice-Bot/1.0")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("poster status %d", resp.StatusCode)
	}

	const maxPosterBytes = 18 << 20 // 18MB stays safely inside Gemini's 20MB inline limit.
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxPosterBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxPosterBytes {
		return nil, "", fmt.Errorf("poster exceeds %d bytes", maxPosterBytes)
	}

	mimeType := strings.Split(resp.Header.Get("Content-Type"), ";")[0]
	mimeType = strings.TrimSpace(strings.ToLower(mimeType))
	if mimeType == "" || mimeType == "application/octet-stream" {
		lowerURL := strings.ToLower(posterURL)
		switch {
		case strings.HasSuffix(lowerURL, ".pdf"):
			mimeType = "application/pdf"
		case strings.HasSuffix(lowerURL, ".png"):
			mimeType = "image/png"
		case strings.HasSuffix(lowerURL, ".jpg"), strings.HasSuffix(lowerURL, ".jpeg"):
			mimeType = "image/jpeg"
		default:
			mimeType = http.DetectContentType(data)
		}
	}
	return data, mimeType, nil
}

func parseRSSDate(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC()
		}
	}
	return time.Now().UTC()
}

func capItems(items []FeedItem, limit int) []FeedItem {
	if limit > 0 && len(items) > limit {
		return items[:limit]
	}
	return items
}

func seedBulletins() []FeedItem {
	return []FeedItem{
		{
			GUID:        "urn:scamshield:seed:nov-2026-job-scam",
			Title:       "Monthly Scams Bulletin Issue 11 - Job Scams on Messaging Apps",
			Description: "Scammers recruit individuals through social media and messaging apps, offering easy money for simple tasks before demanding upfront top-ups.",
			PosterURL:   "seed://nov-2026-job-scam",
			SourceURL:   "https://www.scamshield.gov.sg/resources/scam-bulletins/",
			PublishedAt: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC),
		},
		{
			GUID:        "urn:scamshield:seed:sep-2026-ecommerce",
			Title:       "Monthly Scams Bulletin Issue 09 - E-Commerce Scams Alert",
			Description: "E-commerce scams are on the rise! Scammers pose as buyers or sellers and move chats off-platform to trick victims with fake PayNow screenshots or phishing links.",
			PosterURL:   "seed://sep-2026-ecommerce",
			SourceURL:   "https://www.scamshield.gov.sg/resources/scam-bulletins/",
			PublishedAt: time.Date(2026, 9, 18, 0, 0, 0, 0, time.UTC),
		},
		{
			GUID:        "urn:scamshield:seed:jul-2026-tech-support",
			Title:       "Monthly Scams Bulletin Issue 07 - Fake Tech Support Pop-Ups",
			Description: "Scammers use fake Microsoft pop-up alerts claiming your computer is infected to trick victims into calling a technical support number and granting remote access.",
			PosterURL:   "seed://jul-2026-tech-support",
			SourceURL:   "https://www.scamshield.gov.sg/resources/scam-bulletins/",
			PublishedAt: time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC),
		},
	}
}
