package config

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"os"
)

type Config struct {
	DBPath    string
	JWTSecret string
	Port      string
}

func Load() *Config {
	cfg := &Config{
		DBPath:    getEnv("DB_PATH", "./auth.db"),
		JWTSecret: getEnv("JWT_SECRET", generateRandomSecret()),
		Port:      getEnv("PORT", "8080"),
	}

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET must be set")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func generateRandomSecret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Println("Warning: Using fallback JWT secret")
		return "default-secret-change-in-production"
	}

	return base64.URLEncoding.EncodeToString(b)
}
