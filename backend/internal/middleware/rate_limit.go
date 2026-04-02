package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"recrutamento-backend/internal/config"

	"github.com/gin-gonic/gin"
)

type RateLimitMiddleware struct {
	enabled bool
	limit   int
	window  time.Duration

	mu      sync.Mutex
	clients map[string]*rateLimitEntry
}

type rateLimitEntry struct {
	count   int
	resetAt time.Time
}

func NewRateLimitMiddleware(env config.Env) *RateLimitMiddleware {
	limit := env.RateLimitRequests
	if limit <= 0 {
		limit = 120
	}

	windowSeconds := env.RateLimitWindowSeconds
	if windowSeconds <= 0 {
		windowSeconds = 60
	}

	return &RateLimitMiddleware{
		enabled: env.RateLimitEnabled,
		limit:   limit,
		window:  time.Duration(windowSeconds) * time.Second,
		clients: map[string]*rateLimitEntry{},
	}
}

func (m *RateLimitMiddleware) Handle() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !m.enabled {
			ctx.Next()
			return
		}

		now := time.Now()
		key := ctx.ClientIP()

		remaining := m.limit
		resetAt := now.Add(m.window)

		m.mu.Lock()
		m.cleanupExpired(now)

		entry, exists := m.clients[key]
		if !exists || now.After(entry.resetAt) {
			entry = &rateLimitEntry{count: 0, resetAt: now.Add(m.window)}
			m.clients[key] = entry
		}

		if entry.count >= m.limit {
			retryAfter := int(entry.resetAt.Sub(now).Seconds())
			if retryAfter < 0 {
				retryAfter = 0
			}

			remaining = 0
			resetAt = entry.resetAt
			m.mu.Unlock()

			ctx.Header("Retry-After", intToString(retryAfter))
			ctx.Header("X-RateLimit-Limit", intToString(m.limit))
			ctx.Header("X-RateLimit-Remaining", intToString(remaining))
			ctx.Header("X-RateLimit-Reset", intToString(int(resetAt.Unix())))
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "limite de requisições excedido"})
			return
		}

		entry.count++
		remaining = m.limit - entry.count
		resetAt = entry.resetAt
		m.mu.Unlock()

		ctx.Header("X-RateLimit-Limit", intToString(m.limit))
		ctx.Header("X-RateLimit-Remaining", intToString(remaining))
		ctx.Header("X-RateLimit-Reset", intToString(int(resetAt.Unix())))
		ctx.Next()
	}
}

func (m *RateLimitMiddleware) cleanupExpired(now time.Time) {
	for key, entry := range m.clients {
		if now.After(entry.resetAt) {
			delete(m.clients, key)
		}
	}
}

func intToString(value int) string {
	return strconv.Itoa(value)
}
