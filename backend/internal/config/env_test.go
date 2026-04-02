package config

import (
	"os"
	"testing"
)

func TestLoadEnvWithDefaultsAndOverrides(t *testing.T) {
	t.Setenv("APP_PORT", "9090")
	t.Setenv("DB_HOST", "db")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASSWORD", "pass")
	t.Setenv("DB_NAME", "name")
	t.Setenv("JWT_SECRET", "secret")
	t.Setenv("CORS_ORIGIN", "http://localhost:3000")
	t.Setenv("COOKIE_NAME", "my_cookie")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("RATE_LIMIT_ENABLED", "false")
	t.Setenv("RATE_LIMIT_REQUESTS", "42")
	t.Setenv("RATE_LIMIT_WINDOW_SECONDS", "15")
	t.Setenv("SEED_ENABLED", "true")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "2525")
	t.Setenv("SMTP_USER", "smtp_user")
	t.Setenv("SMTP_PASS", "smtp_pass")
	t.Setenv("SMTP_FROM", "noreply@example.com")
	t.Setenv("EMAIL_VERIFICATION_CODE_TTL_MINUTES", "12")
	t.Setenv("EMAIL_VERIFICATION_DEBUG", "true")

	env := LoadEnv()
	if env.Port != "9090" || env.DBHost != "db" || env.DBPort != "5433" {
		t.Fatalf("unexpected basic env values: %+v", env)
	}
	if !env.CookieSecure || env.CookieName != "my_cookie" {
		t.Fatalf("unexpected cookie config: %+v", env)
	}
	if env.RateLimitEnabled || env.RateLimitRequests != 42 || env.RateLimitWindowSeconds != 15 {
		t.Fatalf("unexpected rate limit config: %+v", env)
	}
	if !env.SeedEnabled || !env.EmailVerificationDebug || env.EmailVerificationCodeTTLMinutes != 12 {
		t.Fatalf("unexpected flags: %+v", env)
	}
	if env.SMTPHost != "smtp.example.com" || env.SMTPPort != "2525" || env.SMTPFrom != "noreply@example.com" {
		t.Fatalf("unexpected smtp config: %+v", env)
	}
}

func TestGetOrDefaultAndParsersFallbacks(t *testing.T) {
	if err := os.Unsetenv("X_TEST_STRING"); err != nil {
		t.Fatalf("unsetenv failed: %v", err)
	}
	if value := getOrDefault("X_TEST_STRING", "fallback"); value != "fallback" {
		t.Fatalf("expected fallback string, got %s", value)
	}
	if err := os.Setenv("X_TEST_STRING", "value"); err != nil {
		t.Fatalf("setenv failed: %v", err)
	}
	if value := getOrDefault("X_TEST_STRING", "fallback"); value != "value" {
		t.Fatalf("expected overridden string, got %s", value)
	}

	t.Setenv("X_TEST_BOOL", "invalid")
	if value := getBoolOrDefault("X_TEST_BOOL", true); !value {
		t.Fatal("expected bool fallback true")
	}
	t.Setenv("X_TEST_BOOL", "false")
	if value := getBoolOrDefault("X_TEST_BOOL", true); value {
		t.Fatal("expected parsed bool false")
	}

	t.Setenv("X_TEST_INT", "invalid")
	if value := getIntOrDefault("X_TEST_INT", 7); value != 7 {
		t.Fatalf("expected int fallback 7, got %d", value)
	}
	t.Setenv("X_TEST_INT", "99")
	if value := getIntOrDefault("X_TEST_INT", 7); value != 99 {
		t.Fatalf("expected parsed int 99, got %d", value)
	}
}
