package config

import "os"

type Config struct {
	HTTPAddress string
	DatabaseURL string
	CSRFSecret  string
}

func Load() Config {
	return Config{
		HTTPAddress: valueOrDefault("HTTP_ADDRESS", ":8080"),
		DatabaseURL: valueOrDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/bank?sslmode=disable"),
		CSRFSecret:  valueOrDefault("CSRF_SECRET", "troque-este-segredo-em-producao"),
	}
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
