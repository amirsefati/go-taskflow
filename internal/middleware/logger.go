package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()

		level := slog.LevelInfo

		switch {
		case status >= 500:
			level = slog.LevelError

		case status >= 400:
			level = slog.LevelWarn
		}

		slog.Log(
			c.Request.Context(),
			level,
			"http request completed",

			"request_id", c.GetString("request_id"),
			"method", c.Request.Method,
			"path", c.FullPath(),
			"status", status,
			"latency_ms", float64(duration.Microseconds())/1000,
			"response_bytes", c.Writer.Size(),
			"client_ip", c.ClientIP(),
			"user_id", GetUserID(c),
		)
	}
}
