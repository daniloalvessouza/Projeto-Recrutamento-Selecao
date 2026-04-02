package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type RequestLogger struct {
	logger *slog.Logger
}

func NewRequestLogger() RequestLogger {
	return RequestLogger{
		logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}
}

func (m RequestLogger) Handler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		requestID := newRequestID()
		ctx.Header("X-Request-ID", requestID)

		start := time.Now()
		ctx.Next()
		latency := time.Since(start)

		m.logger.Info("http_request",
			slog.String("request_id", requestID),
			slog.String("method", ctx.Request.Method),
			slog.String("path", ctx.Request.URL.Path),
			slog.String("query", ctx.Request.URL.RawQuery),
			slog.Int("status", ctx.Writer.Status()),
			slog.Duration("latency", latency),
			slog.String("client_ip", ctx.ClientIP()),
			slog.String("user_agent", ctx.Request.UserAgent()),
			slog.Int("response_size", ctx.Writer.Size()),
			slog.String("errors", ctx.Errors.String()),
		)
	}
}

func newRequestID() string {
	buffer := make([]byte, 12)
	if _, err := rand.Read(buffer); err != nil {
		return time.Now().Format("20060102150405.000000000")
	}

	return hex.EncodeToString(buffer)
}
