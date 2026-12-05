package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hackathon/scamshield-whatsapp/internal/model"
	"github.com/hackathon/scamshield-whatsapp/internal/newsmaker"
	"github.com/hackathon/scamshield-whatsapp/internal/store"
)

// NewsMakerRunner triggers a NewsMaker ingestion pass on demand.
type NewsMakerRunner interface {
	RunOnce(ctx context.Context) newsmaker.RunSummary
}

// NewRouter builds the HTTP router for the ScamShield WhatsApp backend.
func NewRouter(
	repo store.BulletinRepository,
	objects store.AudioObjectStore,
	maker NewsMakerRunner,
	corsOrigin string,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /api/personas", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"personas": model.AllPersonas(),
			"tones":    model.AllTones(),
		})
	})

	mux.HandleFunc("GET /api/bulletins", func(w http.ResponseWriter, r *http.Request) {
		if repo == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "standalone demo mode"})
			return
		}
		page := parsePositiveInt(r.URL.Query().Get("page"), 1)
		limit := parsePositiveInt(r.URL.Query().Get("limit"), 4)

		result, err := repo.ListBulletins(r.Context(), page, limit)
		if err != nil {
			log.Printf("[api] list bulletins error: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load bulletins"})
			return
		}
		writeJSON(w, http.StatusOK, result)
	})

	mux.HandleFunc("GET /api/bulletins/{id}/audio", func(w http.ResponseWriter, r *http.Request) {
		if repo == nil || objects == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "audio store unavailable"})
			return
		}
		bulletinID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || bulletinID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid bulletin id"})
			return
		}

		persona := model.Persona(strings.TrimSpace(r.URL.Query().Get("persona")))
		if _, ok := model.FindPersona(persona); !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid persona"})
			return
		}

		tone := model.Tone(strings.TrimSpace(r.URL.Query().Get("tone")))
		if !model.IsValidTone(tone) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid tone"})
			return
		}

		clip, err := repo.GetAudioClip(r.Context(), bulletinID, persona, tone)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "audio clip not found"})
				return
			}
			log.Printf("[api] get audio clip error: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to lookup audio clip"})
			return
		}

		reader, contentType, size, err := objects.GetAudio(r.Context(), clip.ObjectKey)
		if err != nil {
			log.Printf("[api] stream audio error (%s): %v", clip.ObjectKey, err)
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "audio object unavailable"})
			return
		}
		defer reader.Close()

		w.Header().Set("Content-Type", contentType)
		if size > 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, reader)
	})

	mux.HandleFunc("POST /api/newsmaker/run", func(w http.ResponseWriter, r *http.Request) {
		if maker == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "newsmaker unavailable"})
			return
		}
		summary := maker.RunOnce(r.Context())
		writeJSON(w, http.StatusOK, summary)
	})

	// Serve compiled Angular SPA static assets when STATIC_DIR (default ./web) exists (e.g. Cloud Run).
	staticDir := strings.TrimSpace(os.Getenv("STATIC_DIR"))
	if staticDir == "" {
		staticDir = "./web"
	}
	if info, err := os.Stat(staticDir); err == nil && info.IsDir() {
		fileServer := http.FileServer(http.Dir(staticDir))
		mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" || strings.HasSuffix(r.URL.Path, "/index.html") {
				fileServer.ServeHTTP(w, r)
				return
			}
			cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
			target := filepath.Join(staticDir, cleanPath)
			if st, err := os.Stat(target); err == nil && !st.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
			http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
		})
	}

	return withCORS(corsOrigin, mux)
}

func withCORS(allowOrigin string, next http.Handler) http.Handler {
	if strings.TrimSpace(allowOrigin) == "" {
		allowOrigin = "*"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func parsePositiveInt(raw string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
