package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	SecretKey   string
	Port        string
}

var cfg *Config

func Load() (*Config, error) {
	// Load .env file if exists
	godotenv.Load()

	cfg = &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://oos_admin:oos_secret_2024@localhost:5433/oos_metadata?sslmode=disable"),
		SecretKey:   getEnv("SECRET_KEY", "your-secret-key-for-encryption"),
		Port:        getEnv("PORT", "8000"),
	}

	return cfg, nil
}

func Get() *Config {
	if cfg == nil {
		Load()
	}
	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
