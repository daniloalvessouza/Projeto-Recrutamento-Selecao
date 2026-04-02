package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Env struct {
	Port       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	CORSOrigin string
	CookieName string
	CookieSecure bool
	RateLimitEnabled bool
	RateLimitRequests int
	RateLimitWindowSeconds int
	SeedEnabled bool
	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string
	SMTPFrom string
	EmailVerificationCodeTTLMinutes int
	EmailVerificationDebug bool
}

func LoadEnv() Env {
	_ = godotenv.Load()

	return Env{
		Port:       getOrDefault("APP_PORT", "8080"),
		DBHost:     getOrDefault("DB_HOST", "localhost"),
		DBPort:     getOrDefault("DB_PORT", "5432"),
		DBUser:     getOrDefault("DB_USER", "postgres"),
		DBPassword: getOrDefault("DB_PASSWORD", "postgres"),
		DBName:     getOrDefault("DB_NAME", "recrutamento"),
		JWTSecret:  getOrDefault("JWT_SECRET", "troque-esta-chave"),
		CORSOrigin: getOrDefault("CORS_ORIGIN", "http://localhost:5173"),
		CookieName: getOrDefault("COOKIE_NAME", "recrutamento_token"),
		CookieSecure: getBoolOrDefault("COOKIE_SECURE", false),
		RateLimitEnabled: getBoolOrDefault("RATE_LIMIT_ENABLED", true),
		RateLimitRequests: getIntOrDefault("RATE_LIMIT_REQUESTS", 120),
		RateLimitWindowSeconds: getIntOrDefault("RATE_LIMIT_WINDOW_SECONDS", 60),
		SeedEnabled: getBoolOrDefault("SEED_ENABLED", false),
		SMTPHost: getOrDefault("SMTP_HOST", ""),
		SMTPPort: getOrDefault("SMTP_PORT", "587"),
		SMTPUser: getOrDefault("SMTP_USER", ""),
		SMTPPass: getOrDefault("SMTP_PASS", ""),
		SMTPFrom: getOrDefault("SMTP_FROM", ""),
		EmailVerificationCodeTTLMinutes: getIntOrDefault("EMAIL_VERIFICATION_CODE_TTL_MINUTES", 10),
		EmailVerificationDebug: getBoolOrDefault("EMAIL_VERIFICATION_DEBUG", false),
	}
}

func getOrDefault(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getBoolOrDefault(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getIntOrDefault(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}
