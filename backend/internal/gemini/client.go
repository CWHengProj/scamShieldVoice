package gemini

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hackathon/scamshield-whatsapp/internal/model"
)

const geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta/models"

// DigestedBulletin holds the structured output produced by Gemini from a ScamShield poster.
type DigestedBulletin struct {
	Title      string            `json:"title"`
	ScamType   string            `json:"scam_type"`
	Summary    string            `json:"summary"`
	SafetyTips []string          `json:"safety_tips"`
	Scripts    map[string]string `json:"scripts"`
}

// Synthesizer defines the Gemini digest & TTS contract for NewsMaker.
type Synthesizer interface {
	DigestBulletin(ctx context.Context, rawTitle, rawDesc string, posterBytes []byte, posterMime string) (DigestedBulletin, error)
	SynthesizeVoice(ctx context.Context, persona model.PersonaSpec, tone model.Tone, script string) ([]byte, float64, string, error)
}

// Client implements Synthesizer using the Gemini REST & Live APIs (single-provider pipeline).
type Client struct {
	apiKey      string
	digestModel string
	ttsMode     string
	liveModel   string
	ttsModel    string
	httpClient  *http.Client
	allowSeed   bool
}

// NewClient creates a Gemini API client.
func NewClient(apiKey, digestModel, ttsMode, liveModel, ttsModel string, allowSeedFallback bool) *Client {
	if strings.TrimSpace(ttsMode) == "" {
		ttsMode = "tts"
	}
	if strings.TrimSpace(ttsModel) == "" {
		ttsModel = "gemini-3.8-flash-lite-tts"
	}
	if strings.TrimSpace(liveModel) == "" {
		liveModel = "gemini-2.5-flash-native-audio-preview-12-2025"
	}
	return &Client{
		apiKey:      strings.TrimSpace(apiKey),
		digestModel: digestModel,
		ttsMode:     strings.ToLower(strings.TrimSpace(ttsMode)),
		liveModel:   liveModel,
		ttsModel:    ttsModel,
		allowSeed:   allowSeedFallback,
		httpClient: &http.Client{
			Timeout: 90 * time.Second,
		},
	}
}

// DigestBulletin sends the ScamShield bulletin poster (PDF/image) and description to Gemini
// and returns a structured summary plus 12 scripts starting with "Eh, did you hear?".
func (c *Client) DigestBulletin(ctx context.Context, rawTitle, rawDesc string, posterBytes []byte, posterMime string) (DigestedBulletin, error) {
	if c.apiKey == "" {
		if c.allowSeed {
			return deterministicDigest(rawTitle, rawDesc), nil
		}
		return DigestedBulletin{}, fmt.Errorf("GEMINI_API_KEY is required")
	}

	parts := make([]map[string]any, 0, 2)
	if len(posterBytes) > 0 && posterMime != "" {
		parts = append(parts, map[string]any{
			"inline_data": map[string]any{
				"mime_type": posterMime,
				"data":      base64.StdEncoding.EncodeToString(posterBytes),
			},
		})
	}

	prompt := buildDigestPrompt(rawTitle, rawDesc)
	parts = append(parts, map[string]any{"text": prompt})

	reqBody := map[string]any{
		"contents": []map[string]any{
			{"parts": parts},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
		},
	}

	respJSON, err := c.postGenerateContent(ctx, c.digestModel, reqBody)
	if err != nil {
		return DigestedBulletin{}, fmt.Errorf("gemini digest: %w", err)
	}

	textOut, err := extractFirstText(respJSON)
	if err != nil {
		return DigestedBulletin{}, fmt.Errorf("extract digest text: %w", err)
	}

	var digested DigestedBulletin
	if err := json.Unmarshal([]byte(cleanJSONFence(textOut)), &digested); err != nil {
		return DigestedBulletin{}, fmt.Errorf("parse digest json: %w", err)
	}

	normalizeDigested(&digested, rawTitle, rawDesc)
	return digested, nil
}

// SynthesizeVoice calls Gemini Live Native Audio (with en-SG accent conditioning) or
// falls back to Gemini REST TTS to generate a WAV clip for the persona and tone.
func (c *Client) SynthesizeVoice(ctx context.Context, persona model.PersonaSpec, tone model.Tone, script string) ([]byte, float64, string, error) {
	script = ensureEhDidYouHear(script)

	if c.apiKey == "" {
		if c.allowSeed {
			wav, dur := GenerateFallbackChimeWAV(tone == model.ToneUrgent)
			return wav, dur, "fallback", nil
		}
		return nil, 0, "", fmt.Errorf("GEMINI_API_KEY is required for TTS")
	}

	if c.ttsMode == "live" {
		wav, dur, err := c.synthesizeViaLive(ctx, persona, tone, script)
		if err == nil {
			return wav, dur, "gemini-live", nil
		}
		// Fall back cleanly to REST TTS if Live WebSocket fails transiently.
	}

	ttsPrompt := buildDirectorTTSPrompt(persona, tone, script)

	reqBody := map[string]any{
		"contents": []map[string]any{
			{
				"parts": []map[string]any{
					{"text": ttsPrompt},
				},
			},
		},
		"generationConfig": map[string]any{
			"responseModalities": []string{"AUDIO"},
			"speechConfig": map[string]any{
				"languageCode": "en-SG",
				"voiceConfig": map[string]any{
					"prebuiltVoiceConfig": map[string]any{
						"voiceName": persona.VoiceName,
					},
				},
			},
		},
	}

	respJSON, err := c.postGenerateContent(ctx, c.ttsModel, reqBody)
	if err != nil {
		return nil, 0, "", fmt.Errorf("gemini tts (%s/%s): %w", persona.ID, tone, err)
	}

	audioBytes, mimeType, err := extractAudioBytes(respJSON)
	if err != nil {
		return nil, 0, "", fmt.Errorf("extract tts audio (%s/%s): %w", persona.ID, tone, err)
	}

	// Gemini TTS typically returns raw PCM (audio/L16;codec=pcm;rate=24000). Wrap to WAV if not already WAV.
	if strings.Contains(strings.ToLower(mimeType), "wav") {
		dur := float64(len(audioBytes)) / float64(defaultSampleRate*2)
		return audioBytes, dur, "gemini", nil
	}

	wav, dur := WrapPCMToWAV(audioBytes, defaultSampleRate, defaultChannels, defaultBitsPerSample)
	return wav, dur, "gemini", nil
}

func (c *Client) postGenerateContent(ctx context.Context, modelName string, payload any) (map[string]any, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/%s:generateContent?key=%s", geminiBaseURL, modelName, c.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(raw))
	}

	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	return parsed, nil
}

func extractFirstText(resp map[string]any) (string, error) {
	candidates, ok := resp["candidates"].([]any)
	if !ok || len(candidates) == 0 {
		return "", fmt.Errorf("no candidates in gemini response")
	}
	cand, _ := candidates[0].(map[string]any)
	content, _ := cand["content"].(map[string]any)
	parts, _ := content["parts"].([]any)
	for _, p := range parts {
		pm, _ := p.(map[string]any)
		if text, ok := pm["text"].(string); ok && strings.TrimSpace(text) != "" {
			return text, nil
		}
	}
	return "", fmt.Errorf("no text part in gemini response")
}

func extractAudioBytes(resp map[string]any) ([]byte, string, error) {
	candidates, ok := resp["candidates"].([]any)
	if !ok || len(candidates) == 0 {
		return nil, "", fmt.Errorf("no candidates in gemini tts response")
	}
	cand, _ := candidates[0].(map[string]any)
	content, _ := cand["content"].(map[string]any)
	parts, _ := content["parts"].([]any)
	for _, p := range parts {
		pm, _ := p.(map[string]any)
		inline, ok := pm["inlineData"].(map[string]any)
		if !ok {
			inline, ok = pm["inline_data"].(map[string]any)
		}
		if !ok {
			continue
		}
		b64, _ := inline["data"].(string)
		mime, _ := inline["mimeType"].(string)
		if mime == "" {
			mime, _ = inline["mime_type"].(string)
		}
		if b64 != "" {
			decoded, err := base64.StdEncoding.DecodeString(b64)
			if err != nil {
				return nil, "", fmt.Errorf("decode base64 audio: %w", err)
			}
			return decoded, mime, nil
		}
	}
	return nil, "", fmt.Errorf("no inline audio data in gemini tts response")
}

func cleanJSONFence(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func buildDirectorTTSPrompt(persona model.PersonaSpec, tone model.Tone, script string) string {
	style := "Warm, conversational, calm kopi-shop chat pacing so elderly relatives feel reassured."
	scene := "Quiet Singaporean living room; sending a caring WhatsApp voice note to elderly parents."
	if tone == model.ToneUrgent {
		style = "Urgent, concerned, brisk warning energy—earnest family alert without shouting."
		scene = "Immediate warning voice note sent right after seeing a ScamShield alert."
	}

	return fmt.Sprintf(`# AUDIO PROFILE
Persona: %s (Elderly %s in their late 60s to 70s)
Age & Vocal Quality: Mature elderly Singaporean senior voice—warm, slightly weathered timbre, gentle elder cadence, caring grandparent/uncle/auntie energy.
Accent: Authentic Singaporean English (Singlish syllable-timed pacing, natural local intonation on particles like 'lah', 'ah', 'leh', 'okay')
Style: %s

## THE SCENE
%s

### DIRECTOR'S NOTES
Keep the voice distinctly elderly (65-75 years old) and Singaporean. Keep consonants clear for elderly listeners, avoid American or British rhoticity drift, and read ONLY the transcript below word-for-word without adding commentary.

Transcript:
%s`, persona.DisplayName, persona.AccentCue, style, scene, script)
}

func buildDigestPrompt(rawTitle, rawDesc string) string {
	var keys []string
	for _, p := range model.AllPersonas() {
		for _, t := range model.AllTones() {
			keys = append(keys, model.ScriptKey(p.ID, t))
		}
	}

	return fmt.Sprintf(`You are helping Singaporean families protect elderly parents and grandparents from scams using official ScamShield bulletins.
Analyze the attached ScamShield poster (if provided) and the feed text below:
Title: %s
Summary: %s

Return a JSON object with exact fields:
{
  "title": "Short clear scam alert headline (max 80 chars)",
  "scam_type": "Category such as Job Scam, E-Commerce Scam, Tech Support Scam, Investment Scam, or Phishing Scam",
  "summary": "2-3 simple, clear sentences explaining the scam tactic and warning signs for elderly readers.",
  "safety_tips": ["3 concise, actionable tips starting with a verb"],
  "scripts": {
    // Include ALL 12 keys: %s
  }
}

Rules for EVERY script in "scripts":
1. MUST start verbatim with: "Eh, did you hear?"
2. Get straight to the point—NO filler like "just sharing nicely", NO corporate PSA/advertisement tone, and NO robotic hotline slogans. Sound like a real Singaporean uncle or auntie talking personally to their own family/grandchildren on WhatsApp.
3. Include specific, concrete details from the bulletin/poster PDF (dollar losses, case numbers, exact scammer tricks like borrowing bank accounts/SIM cards/Singpass or collecting cash/gold, and real penalties or risks).
4. Keep each script 35-55 words, tailored to the elderly persona (Chinese/Malay/Tamil uncle or auntie) and tone (urgent = worried family warning; relaxed = personal chat with relatives), and end naturally by saying you heard it from ScamShield (e.g., "I heard this from ScamShield.").`,
		rawTitle, rawDesc, strings.Join(keys, ", "))
}

func normalizeDigested(d *DigestedBulletin, rawTitle, rawDesc string) {
	if strings.TrimSpace(d.Title) == "" {
		d.Title = rawTitle
	}
	if strings.TrimSpace(d.ScamType) == "" {
		d.ScamType = "Scam Alert"
	}
	if strings.TrimSpace(d.Summary) == "" {
		d.Summary = rawDesc
	}
	if len(d.SafetyTips) == 0 {
		d.SafetyTips = []string{
			"Pause and verify unexpected calls or messages with family first.",
			"Never share Singpass, bank OTPs, or transfer money to strangers.",
			"Check with the official ScamShield app or call the 1799 Helpline.",
		}
	}
	if d.Scripts == nil {
		d.Scripts = make(map[string]string)
	}
	for _, p := range model.AllPersonas() {
		for _, t := range model.AllTones() {
			key := model.ScriptKey(p.ID, t)
			script := strings.TrimSpace(d.Scripts[key])
			if script == "" {
				script = fallbackScript(p, t, d.Title, d.Summary)
			}
			d.Scripts[key] = ensureEhDidYouHear(script)
		}
	}
}

func ensureEhDidYouHear(script string) string {
	trimmed := strings.TrimSpace(script)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "eh, did you hear?") || strings.HasPrefix(lower, "eh did you hear?") {
		return trimmed
	}
	return "Eh, did you hear? " + trimmed
}

func fallbackScript(p model.PersonaSpec, tone model.Tone, title, summary string) string {
	if tone == model.ToneUrgent {
		return fmt.Sprintf(
			"Eh, did you hear? Careful lah! Got scam going around about %s. %s Don't click any links or transfer money—I heard this from ScamShield, call 1799 if unsure!",
			title, summary,
		)
	}
	return fmt.Sprintf(
		"Eh, did you hear? Just sharing nicely about %s. %s Take note okay, if anything looks suspicious just ask us—I heard this from ScamShield!",
		title, summary,
	)
}

func deterministicDigest(rawTitle, rawDesc string) DigestedBulletin {
	d := DigestedBulletin{
		Title:    rawTitle,
		ScamType: inferScamType(rawTitle, rawDesc),
		Summary:  rawDesc,
		SafetyTips: []string{
			"Never pay upfront fees or transfer money for unverified prizes, jobs, or support.",
			"Do not install unknown remote-access apps or share bank OTPs.",
			"Verify suspicious messages using the official ScamShield app or call 1799.",
		},
		Scripts: make(map[string]string),
	}
	normalizeDigested(&d, rawTitle, rawDesc)
	return d
}

func inferScamType(title, desc string) string {
	combined := strings.ToLower(title + " " + desc)
	switch {
	case strings.Contains(combined, "job") || strings.Contains(combined, "commission"):
		return "Job Scam"
	case strings.Contains(combined, "e-commerce") || strings.Contains(combined, "carousell"):
		return "E-Commerce Scam"
	case strings.Contains(combined, "lucky draw"):
		return "Lucky Draw Scam"
	case strings.Contains(combined, "microsoft") || strings.Contains(combined, "technical support"):
		return "Tech Support Scam"
	case strings.Contains(combined, "investment"):
		return "Investment Scam"
	default:
		return "Scam Alert"
	}
}
