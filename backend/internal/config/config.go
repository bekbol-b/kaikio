package config

import (
	"fmt"
	"os"
)

type Config struct {
	AppPort      string
	JWTSecret    string
	PostgresHost string
	PostgresPort string
	PostgresUser string
	PostgresPass string
	PostgresDB   string

	// PublicURL is the client site (kaikio.com); WebIndexURL is where the
	// API fetches the app's index.html for booking pages with link previews.
	PublicURL   string
	WebIndexURL string
}

func Load() Config {
	return Config{
		AppPort:      getEnv("APP_PORT", "8080"),
		JWTSecret:    getEnv("JWT_SECRET", "dev-secret-change-me"),
		PostgresHost: getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort: getEnv("POSTGRES_PORT", "5432"),
		PostgresUser: getEnv("POSTGRES_USER", "kikioki"),
		PostgresPass: getEnv("POSTGRES_PASSWORD", "kikioki"),
		PostgresDB:   getEnv("POSTGRES_DB", "kikioki"),
		PublicURL:    getEnv("PUBLIC_URL", "https://kaikio.com"),
		WebIndexURL:  getEnv("WEB_INDEX_URL", "http://frontend:81/index.html"),
	}
}

func (c Config) PostgresDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.PostgresUser, c.PostgresPass, c.PostgresHost, c.PostgresPort, c.PostgresDB)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
