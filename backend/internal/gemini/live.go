package gemini

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hackathon/scamshield-whatsapp/internal/model"
)

const geminiLiveWSBase = "wss://generativelanguage.googleapis.com/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent"

// synthesizeViaLive opens a Gemini Live BidiGenerateContent WebSocket session configured
// with en-SG accent conditioning and persona system instructions, sends the exact script,
// and collects all 24kHz PCM audio chunks until turnComplete.
func (c *Client) synthesizeViaLive(ctx context.Context, persona model.PersonaSpec, tone model.Tone, script string) ([]byte, float64, error) {
	liveCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	wsURL := fmt.Sprintf("%s?key=%s", geminiLiveWSBase, c.apiKey)
	dialer := websocket.Dialer{
		HandshakeTimeout: 15 * time.Second,
	}
	conn, resp, err := dialer.DialContext(liveCtx, wsURL, http.Header{})
	if err != nil {
		if resp != nil {
			return nil, 0, fmt.Errorf("dial gemini live (status %d): %w", resp.StatusCode, err)
		}
		return nil, 0, fmt.Errorf("dial gemini live: %w", err)
	}
	defer conn.Close()

	toneCue := "relaxed, warm, reassuring kopi-chat Singlish pace so elderly relatives feel calm and informed"
	if tone == model.ToneUrgent {
		toneCue = "urgent, concerned, brisk warning tone so elderly relatives pay immediate attention and don't fall for the scam"
	}

	systemPrompt := fmt.Sprintf(
		"# AUDIO PROFILE\n"+
			"Role: Elderly %s (%s, late 60s to 70s) sending a WhatsApp voice note to fellow elderly Singaporean relatives.\n"+
			"Vocal Quality: Mature senior Singaporean voice—warm, slightly weathered elder timbre and gentle cadence.\n"+
			"Accent: Authentic Singaporean English (Singlish syllable-timed cadence, natural local intonation, no American/British accent drift).\n"+
			"Delivery: %s.\n\n"+
			"### DIRECTOR'S NOTES\n"+
			"Keep consonants clear for elderly listeners. Read ONLY the exact script the user gives you word-for-word, starting right away with \"Eh, did you hear?\" "+
			"Do not add extra greetings, explanations, or sign-offs.",
		persona.DisplayName,
		persona.AccentCue,
		toneCue,
	)

	modelResource := c.liveModel
	if !strings.HasPrefix(modelResource, "models/") {
		modelResource = "models/" + modelResource
	}

	setupMsg := map[string]any{
		"setup": map[string]any{
			"model": modelResource,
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
			"systemInstruction": map[string]any{
				"parts": []map[string]any{
					{"text": systemPrompt},
				},
			},
		},
	}

	if err := conn.WriteJSON(setupMsg); err != nil {
		return nil, 0, fmt.Errorf("send live setup: %w", err)
	}

	// Wait for setupComplete acknowledgment before sending the script turn.
	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			return nil, 0, fmt.Errorf("read live setup ack: %w", err)
		}
		var frame map[string]any
		if err := json.Unmarshal(msgBytes, &frame); err != nil {
			continue
		}
		if _, ok := frame["setupComplete"]; ok {
			break
		}
	}

	turnMsg := map[string]any{
		"clientContent": map[string]any{
			"turns": []map[string]any{
				{
					"role": "user",
					"parts": []map[string]any{
						{"text": "Read this exact WhatsApp voice note script aloud:\n" + script},
					},
				},
			},
			"turnComplete": true,
		},
	}

	if err := conn.WriteJSON(turnMsg); err != nil {
		return nil, 0, fmt.Errorf("send live script turn: %w", err)
	}

	var pcmBuf bytes.Buffer
	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			if pcmBuf.Len() > 0 {
				break
			}
			return nil, 0, fmt.Errorf("read live audio stream: %w", err)
		}

		var frame map[string]any
		if err := json.Unmarshal(msgBytes, &frame); err != nil {
			continue
		}

		serverContent, ok := frame["serverContent"].(map[string]any)
		if !ok {
			continue
		}

		if modelTurn, ok := serverContent["modelTurn"].(map[string]any); ok {
			if parts, ok := modelTurn["parts"].([]any); ok {
				for _, p := range parts {
					pm, _ := p.(map[string]any)
					inline, ok := pm["inlineData"].(map[string]any)
					if !ok {
						inline, ok = pm["inline_data"].(map[string]any)
					}
					if !ok {
						continue
					}
					if b64, _ := inline["data"].(string); b64 != "" {
						chunk, err := base64.StdEncoding.DecodeString(b64)
						if err == nil {
							pcmBuf.Write(chunk)
						}
					}
				}
			}
		}

		if done, _ := serverContent["turnComplete"].(bool); done {
			break
		}
	}

	if pcmBuf.Len() == 0 {
		return nil, 0, fmt.Errorf("gemini live returned empty audio stream")
	}

	wav, dur := WrapPCMToWAV(pcmBuf.Bytes(), defaultSampleRate, defaultChannels, defaultBitsPerSample)
	return wav, dur, nil
}
