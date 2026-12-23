package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	GinMode          string
	JWTSecret        string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	DBSSLMode        string
	RedisURL         string
	RabbitMQURL      string
	DemoUserEmail    string
	DemoUserPassword string
	AllowedOrigins   []string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:             getEnv("PORT", "8080"),
		GinMode:          getEnv("GIN_MODE", "release"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		DBHost:           os.Getenv("DB_HOST"),
		DBPort:           os.Getenv("DB_PORT"),
		DBUser:           getEnv("DB_USER", "postgres"),
		DBPassword:       getEnv("DB_PASSWORD", "postgres"),
		DBName:           getEnv("DB_NAME", "postgres"),
		DBSSLMode:        getEnv("DB_SSLMODE", "disable"),
		RedisURL:         getEnv("REDIS_URL", "localhost:6379"),
		RabbitMQURL:      getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		DemoUserEmail:    os.Getenv("DEMO_USER_EMAIL"),
		DemoUserPassword: os.Getenv("DEMO_USER_PASSWORD"),
		AllowedOrigins:   parseOrigins(os.Getenv("ALLOWED_ORIGINS")),
	}

	if cfg.DBHost == "" || cfg.DBPort == "" {
		return nil, fmt.Errorf("missing required DB_HOST or DB_PORT env vars")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("missing required JWT_SECRET env var")
	}

	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func parseOrigins(raw string) []string {
	if raw == "" {
		return []string{
			"https://bookboy.app",
			"https://www.bookboy.app",
			"https://api.bookboy.app",
			"http://localhost:5173",
			"http://localhost:8080",
		}
	}
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}
