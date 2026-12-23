package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	Port            string
	JWTSecret       string
	JWTExpiresHours int
	PostgresDSN     string
	MongoURI        string
	MongoDB         string
	CORSOrigins     string
}

// Load reads environment variables (with .env fallback) and applies defaults.
func Load() *Config {
	_ = godotenv.Load()

	expHours, err := strconv.Atoi(getEnv("JWT_EXPIRES_HOURS", "24"))
	if err != nil || expHours <= 0 {
		expHours = 24
	}

	return &Config{
		Port:            getEnv("PORT", "8080"),
		JWTSecret:       getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		JWTExpiresHours: expHours,
		PostgresDSN:     getEnv("POSTGRES_DSN", "postgres://postgres:postgrespassword@localhost:5432/tasktodo_db?sslmode=disable"),
		MongoURI:        getEnv("MONGO_URI", "mongodb://mongo:mongopassword@localhost:27017/?authSource=admin"),
		MongoDB:         getEnv("MONGO_DB", "tasktodo_audit"),
		CORSOrigins:     getEnv("CORS_ORIGINS", "http://localhost:5173,http://localhost:3000"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
