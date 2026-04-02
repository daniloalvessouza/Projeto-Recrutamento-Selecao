package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"recrutamento-backend/internal/config"

	"github.com/gin-gonic/gin"
)

func TestRateLimitMiddlewareBlocksAfterLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	m := NewRateLimitMiddleware(config.Env{
		RateLimitEnabled:       true,
		RateLimitRequests:      1,
		RateLimitWindowSeconds: 60,
	})

	router.Use(m.Handle())
	router.GET("/api/test", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"ok": true})
	})

	first := httptest.NewRecorder()
	router.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/test", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("expected 200 on first request, got %d", first.Code)
	}

	second := httptest.NewRecorder()
	router.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/api/test", nil))
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on second request, got %d", second.Code)
	}
	if second.Header().Get("X-RateLimit-Limit") == "" || second.Header().Get("Retry-After") == "" {
		t.Fatal("expected rate-limit headers")
	}
}

func TestRateLimitMiddlewareDisabledPassesThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	m := NewRateLimitMiddleware(config.Env{RateLimitEnabled: false})
	router.Use(m.Handle())
	router.GET("/api/test", func(ctx *gin.Context) {
		ctx.Status(http.StatusNoContent)
	})

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/test", nil))
	if response.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", response.Code)
	}
}

func TestIntToString(t *testing.T) {
	if intToString(42) != "42" {
		t.Fatalf("unexpected conversion: %s", intToString(42))
	}
}
