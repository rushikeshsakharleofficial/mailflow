package config

import (
	"log"
	"os"
)

type Config struct {
	DatabaseURL  string
	RedisURL     string
	JWTSecret    string
	AESKey       string
	Port         string
	FrontendURL  string

	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string

	OutlookClientID     string
	OutlookClientSecret string
	OutlookRedirectURL  string

	ZohoClientID     string
	ZohoClientSecret string
	ZohoRedirectURL  string
}

func Load() *Config {
	jwtSecret := mustEnv("JWT_SECRET")
	aesKey := mustEnv("AES_ENCRYPTION_KEY")
	if len(jwtSecret) < 32 || len(aesKey) < 32 {
		log.Fatal("JWT_SECRET and AES_ENCRYPTION_KEY must be set and at least 32 characters long")
	}

	return &Config{
		DatabaseURL:  mustEnv("DATABASE_URL"),
		RedisURL:     getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:    jwtSecret,
		AESKey:       aesKey,
		Port:         getEnv("PORT", "8080"),
		FrontendURL:  getEnv("FRONTEND_URL", "http://localhost:5173"),

		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),

		OutlookClientID:     os.Getenv("OUTLOOK_CLIENT_ID"),
		OutlookClientSecret: os.Getenv("OUTLOOK_CLIENT_SECRET"),
		OutlookRedirectURL:  os.Getenv("OUTLOOK_REDIRECT_URL"),

		ZohoClientID:     os.Getenv("ZOHO_CLIENT_ID"),
		ZohoClientSecret: os.Getenv("ZOHO_CLIENT_SECRET"),
		ZohoRedirectURL:  os.Getenv("ZOHO_REDIRECT_URL"),
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("required env var missing: " + key)
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
