package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port            string
	DatabaseURL     string
	BaseURL         string
	IPHashSalt      string
	CacheTTL        time.Duration
	CacheMaxEntries int
	RateWindow      time.Duration
	CreateLimit     int
	APILimit        int
	RedirectLimit   int
}

func Load() Config {
	return Config{
		Port:            env("PORT", "8080"),
		DatabaseURL:     env("DATABASE_URL", "postgres://shortify:shortify@localhost:5432/shortify?sslmode=disable"),
		BaseURL:         strings.TrimRight(env("BASE_URL", "http://localhost:8080"), "/"),
		IPHashSalt:      env("IP_HASH_SALT", "dev-salt-change-me"),
		CacheTTL:        time.Duration(envInt("CACHE_TTL_SECONDS", 3600)) * time.Second,
		CacheMaxEntries: envInt("CACHE_MAX_ENTRIES", 10000),
		RateWindow:      time.Minute,
		CreateLimit:     envInt("CREATE_LIMIT_PER_MIN", 10),
		APILimit:        envInt("API_LIMIT_PER_MIN", 60),
		RedirectLimit:   envInt("REDIRECT_LIMIT_PER_MIN", 120),
	}
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		log.Printf("invalid value for %s, using default %d", key, fallback)
		return fallback
	}
	return n
}
