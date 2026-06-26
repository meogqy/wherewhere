package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Env                string
	HTTPPort           int
	DatabaseURL        string
	RedisURL           string
	JWTSecret          string
	POCToken           string
	CORSAllowedOrigins string
	// APNs (optional)
	APNSKeyPath      string
	APNSKeyID        string
	APNSTeamID       string
	APNSTopic        string
	APNSProduction   bool
	AppStoreSandbox      bool
	FCMCredentialsPath   string
	GoogleServiceAccountPath string
	PlayPackageName      string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port, err := strconv.Atoi(getEnv("HTTP_PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("HTTP_PORT: %w", err)
	}

	cfg := &Config{
		Env:                getEnv("APP_ENV", "development"),
		HTTPPort:           port,
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://wherewhere:wherewhere@localhost:5432/wherewhere?sslmode=disable"),
		RedisURL:           getEnv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:          getEnv("JWT_SECRET", "dev-change-me"),
		POCToken:           getEnv("POC_TOKEN", "dev-poc-secret"),
		CORSAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", ""),
		APNSKeyPath:    getEnv("APNS_KEY_PATH", ""),
		APNSKeyID:      getEnv("APNS_KEY_ID", ""),
		APNSTeamID:     getEnv("APNS_TEAM_ID", ""),
		APNSTopic:      getEnv("APNS_TOPIC", "app.wherewhere.ios"),
		APNSProduction:     getEnv("APNS_PRODUCTION", "false") == "true",
		AppStoreSandbox:    getEnv("APP_STORE_SANDBOX", "true") == "true",
		FCMCredentialsPath:       getEnv("FCM_CREDENTIALS_PATH", ""),
		GoogleServiceAccountPath: getEnv("GOOGLE_SERVICE_ACCOUNT_PATH", ""),
		PlayPackageName:          getEnv("PLAY_PACKAGE_NAME", "app.wherewhere.android"),
	}

	if cfg.JWTSecret == "dev-change-me" && cfg.Env == "production" {
		return nil, fmt.Errorf("JWT_SECRET must be set in production")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
