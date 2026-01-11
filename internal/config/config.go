package config

import "time"

type Config struct {
	ServerAddress string
	DatabaseURL   string
	JWTSecret     string
	JWTExpiry     time.Duration
}

func Load() *Config {
	return &Config{
		ServerAddress: ":8080",
		DatabaseURL:   "postgres://user:pass@localhost/db?sslmode=disable",
		JWTSecret:     "dev-secret",
		JWTExpiry:     24 * time.Hour,
	}
}
