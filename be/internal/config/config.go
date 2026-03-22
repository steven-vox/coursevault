package config

import (
	"os"
	"time"
)

// Config holds all configuration for the application.
type Config struct {
	Port           string
	DatabaseURL    string
	RedisURL       string
	JWTSecret      string
	JWTExpiry      time.Duration
	GoogleClientID string
	CORSOrigin     string
	CacheTTL       time.Duration

	// AccessTokenTTL is how long a cached Google access token is considered valid.
	AccessTokenTTL time.Duration
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://coursevault:coursevault@postgres:5432/coursevault?sslmode=disable"),
		RedisURL:       getEnv("REDIS_URL", "redis://redis:6379/0"),
		JWTSecret:      getEnv("JWT_SECRET", ""),
		JWTExpiry:      7 * 24 * time.Hour, // 7 days
		GoogleClientID: getEnv("GOOGLE_CLIENT_ID", ""),
		CORSOrigin:     getEnv("CORS_ORIGIN", "http://localhost:3000"),
		CacheTTL:       1 * time.Hour,
		AccessTokenTTL: 1 * time.Hour,
	}
}

// TokenExpiry returns the time when a newly received access token will expire.
func (c *Config) TokenExpiry() time.Time {
	return time.Now().Add(c.AccessTokenTTL)
}

// DSN returns the database connection string in a format GORM expects.
func (c *Config) DSN() string {
	return c.DatabaseURL
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
