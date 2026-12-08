// Package config reads application settings from environment variables.
// Every value has a development default so `app serve` works with no setup.
package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Addr       string         // APP_ADDR
	DBPath     string         // APP_DB_PATH
	BaseURL    string         // APP_BASE_URL, used to build share links
	Location   *time.Location // APP_TZ
	VenueName  string         // APP_VENUE_NAME
	Production bool           // APP_ENV=production → Secure cookies etc.
	TrustProxy bool           // APP_TRUST_PROXY=1: client IP from X-Forwarded-For (behind Caddy)
}

func Load() (*Config, error) {
	tzName := env("APP_TZ", "Europe/Istanbul")
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return nil, fmt.Errorf("APP_TZ %q: %w", tzName, err)
	}

	c := &Config{
		Addr:       env("APP_ADDR", ":8080"),
		DBPath:     env("APP_DB_PATH", "data/app.db"),
		BaseURL:    env("APP_BASE_URL", "http://localhost:8080"),
		Location:   loc,
		VenueName:  env("APP_VENUE_NAME", "Restoran"),
		Production: env("APP_ENV", "development") == "production",
		TrustProxy: env("APP_TRUST_PROXY", "0") == "1",
	}

	return c, nil
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
