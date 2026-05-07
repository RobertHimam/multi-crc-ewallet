package handler

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RequestLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		reqID := uuid.New().String()
		c.Set("RequestID", reqID)
		c.Header("X-Request-ID", reqID)

		c.Next()

		duration := time.Since(start)

		slog.Info("HTTP Request",
			slog.String("request_id", reqID),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", c.Writer.Status()),
			slog.String("ip", c.ClientIP()),
			slog.Duration("duration", duration),
			slog.String("errors", c.Errors.String()),
		)
	}
}
