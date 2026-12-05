package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/hackathon/scamshield-whatsapp/internal/api"
	"github.com/hackathon/scamshield-whatsapp/internal/config"
	"github.com/hackathon/scamshield-whatsapp/internal/gemini"
	"github.com/hackathon/scamshield-whatsapp/internal/newsmaker"
	"github.com/hackathon/scamshield-whatsapp/internal/store"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	standaloneDemo := strings.EqualFold(strings.TrimSpace(os.Getenv("STANDALONE_DEMO")), "true")

	var (
		repo    store.BulletinRepository
		objects store.AudioObjectStore
		runner  api.NewsMakerRunner
	)

	if standaloneDemo {
		log.Printf("[server] STANDALONE_DEMO=true: serving Angular SPA and cached Gemini voice samples without PostgreSQL/S3")
	} else {
		pgStore, err := store.NewPostgresStore(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("connect postgres: %v", err)
		}
		defer pgStore.Close()

		if err := pgStore.Migrate(ctx); err != nil {
			log.Fatalf("migrate postgres: %v", err)
		}

		s3Store, err := store.NewS3Store(
			cfg.S3Endpoint,
			cfg.S3AccessKey,
			cfg.S3SecretKey,
			cfg.S3Bucket,
			cfg.S3Region,
			cfg.S3UseSSL,
		)
		if err != nil {
			log.Fatalf("init s3 store: %v", err)
		}
		if err := s3Store.EnsureBucket(ctx); err != nil {
			log.Fatalf("ensure s3 bucket: %v", err)
		}

		if cfg.GeminiAPIKey == "" {
			log.Printf("[warning] GEMINI_API_KEY is not set; running with deterministic digest and fallback audio chimes")
		}

		geminiClient := gemini.NewClient(
			cfg.GeminiAPIKey,
			cfg.GeminiDigestModel,
			cfg.GeminiTTSMode,
			cfg.GeminiLiveModel,
			cfg.GeminiTTSModel,
			cfg.NewsMakerAllowSeed,
		)
		scraper := newsmaker.NewScamShieldScraper(
			cfg.ScamShieldRSSURL,
			cfg.ScamShieldPageURL,
			cfg.NewsMakerAllowSeed,
		)
		maker := newsmaker.NewService(
			pgStore,
			s3Store,
			scraper,
			geminiClient,
			cfg.NewsMakerInterval,
			cfg.NewsMakerInitialLimit,
			cfg.NewsMakerRunOnBoot,
		)

		go maker.Start(ctx)

		repo = pgStore
		objects = s3Store
		runner = maker
	}

	router := api.NewRouter(repo, objects, runner, cfg.CORSAllowOrigin)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("[server] listening on http://localhost:%s (newsmaker interval=%s)", cfg.Port, cfg.NewsMakerInterval)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("[server] shutting down gracefully...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
