package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// Config holds runtime configuration loaded from /configs/config.yaml and environment variables.
type Config struct {
	Port                     string        `yaml:"port"`
	CORSAllowOrigin          string        `yaml:"cors_allow_origin"`
	GeminiAPIKey             string        `yaml:"gemini_api_key"`
	GeminiDigestModel        string        `yaml:"gemini_digest_model"`
	GeminiTTSMode            string        `yaml:"gemini_tts_mode"`
	GeminiLiveModel          string        `yaml:"gemini_live_model"`
	GeminiTTSModel           string        `yaml:"gemini_tts_model"`
	DatabaseURL              string        `yaml:"database_url"`
	S3Endpoint               string        `yaml:"s3_endpoint"`
	S3AccessKey              string        `yaml:"s3_access_key"`
	S3SecretKey              string        `yaml:"s3_secret_key"`
	S3Bucket                 string        `yaml:"s3_bucket"`
	S3Region                 string        `yaml:"s3_region"`
	S3UseSSL                 bool          `yaml:"s3_use_ssl"`
	ScamShieldRSSURL         string        `yaml:"scamshield_rss_url"`
	ScamShieldPageURL        string        `yaml:"scamshield_page_url"`
	NewsMakerInterval        time.Duration `yaml:"newsmaker_interval"`
	NewsMakerInitialLimit    int           `yaml:"newsmaker_initial_limit"`
	NewsMakerRunOnBoot       bool          `yaml:"newsmaker_run_on_boot"`
	NewsMakerAllowSeed       bool          `yaml:"newsmaker_allow_seed_fallback"`
}

// Load reads .env (if present), optional configs/config.yaml, and environment variables.
func Load() Config {
	// Load .env from repo root or backend working directory if present.
	_ = godotenv.Load("../.env", ".env")

	cfg := Config{
		Port:                  "8080",
		CORSAllowOrigin:       "http://localhost:4200",
		GeminiDigestModel:     "gemini-3.5-flash-lite",
		GeminiTTSMode:         "tts",
		GeminiLiveModel:       "gemini-2.5-flash-native-audio-preview-12-2025",
		GeminiTTSModel:        "gemini-3.8-flash-lite-tts",
		DatabaseURL:           "postgres://scamshield:scamshield_dev@localhost:5432/scamshield?sslmode=disable",
		S3Endpoint:            "localhost:9000",
		S3AccessKey:           "minioadmin",
		S3SecretKey:           "minioadmin",
		S3Bucket:              "scamshield-audio",
		S3Region:              "ap-southeast-1",
		S3UseSSL:              false,
		ScamShieldRSSURL:      "https://www.scamshield.gov.sg/resources/scam-bulletins/rss.xml",
		ScamShieldPageURL:     "https://www.scamshield.gov.sg/resources/scam-bulletins/",
		NewsMakerInterval:     23 * time.Hour,
		NewsMakerInitialLimit: 3,
		NewsMakerRunOnBoot:    true,
		NewsMakerAllowSeed:    true,
	}

	// Optional YAML config in gitignored /configs directory.
	for _, path := range []string{"../configs/config.yaml", "configs/config.yaml"} {
		if data, err := os.ReadFile(path); err == nil {
			_ = yaml.Unmarshal(data, &cfg)
			break
		}
	}

	cfg.Port = envOrDefault("PORT", cfg.Port)
	cfg.CORSAllowOrigin = envOrDefault("CORS_ALLOW_ORIGIN", cfg.CORSAllowOrigin)
	cfg.GeminiAPIKey = envOrDefault("GEMINI_API_KEY", cfg.GeminiAPIKey)
	cfg.GeminiDigestModel = envOrDefault("GEMINI_DIGEST_MODEL", cfg.GeminiDigestModel)
	cfg.GeminiTTSMode = envOrDefault("GEMINI_TTS_MODE", cfg.GeminiTTSMode)
	cfg.GeminiLiveModel = envOrDefault("GEMINI_LIVE_MODEL", cfg.GeminiLiveModel)
	cfg.GeminiTTSModel = envOrDefault("GEMINI_TTS_MODEL", cfg.GeminiTTSModel)
	cfg.DatabaseURL = envOrDefault("DATABASE_URL", cfg.DatabaseURL)
	cfg.S3Endpoint = envOrDefault("S3_ENDPOINT", cfg.S3Endpoint)
	cfg.S3AccessKey = envOrDefault("S3_ACCESS_KEY", cfg.S3AccessKey)
	cfg.S3SecretKey = envOrDefault("S3_SECRET_KEY", cfg.S3SecretKey)
	cfg.S3Bucket = envOrDefault("S3_BUCKET", cfg.S3Bucket)
	cfg.S3Region = envOrDefault("S3_REGION", cfg.S3Region)
	cfg.S3UseSSL = envBoolOrDefault("S3_USE_SSL", cfg.S3UseSSL)
	cfg.ScamShieldRSSURL = envOrDefault("SCAMSHIELD_RSS_URL", cfg.ScamShieldRSSURL)
	cfg.ScamShieldPageURL = envOrDefault("SCAMSHIELD_PAGE_URL", cfg.ScamShieldPageURL)
	cfg.NewsMakerInterval = envDurationOrDefault("NEWSMAKER_INTERVAL", cfg.NewsMakerInterval)
	cfg.NewsMakerInitialLimit = envIntOrDefault("NEWSMAKER_INITIAL_LIMIT", cfg.NewsMakerInitialLimit)
	cfg.NewsMakerRunOnBoot = envBoolOrDefault("NEWSMAKER_RUN_ON_BOOT", cfg.NewsMakerRunOnBoot)
	cfg.NewsMakerAllowSeed = envBoolOrDefault("NEWSMAKER_ALLOW_SEED_FALLBACK", cfg.NewsMakerAllowSeed)

	return cfg
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBoolOrDefault(key string, fallback bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			return parsed
		}
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}

func envDurationOrDefault(key string, fallback time.Duration) time.Duration {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if parsed, err := time.ParseDuration(v); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}
