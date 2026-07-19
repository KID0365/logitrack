package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogger 记录每次 HTTP 请求的结果。
func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		c.Next()

		latency := time.Since(startTime)
		status := c.Writer.Status()

		requestID, _ := c.Get(RequestIDKey)

		attributes := []any{
			"request_id", requestID,
			"method", c.Request.Method,
			"route", c.FullPath(),
			"path", c.Request.URL.Path,
			"status", status,
			"latency_ms", latency.Milliseconds(),
			"client_ip", c.ClientIP(),
			"response_bytes", c.Writer.Size(),
		}

		if len(c.Errors) > 0 {
			attributes = append(
				attributes,
				"gin_errors",
				c.Errors.String(),
			)
		}

		switch {
		case status >= 500:
			logger.Error(
				"http request completed",
				attributes...,
			)

		case status >= 400:
			logger.Warn(
				"http request completed",
				attributes...,
			)

		default:
			logger.Info(
				"http request completed",
				attributes...,
			)
		}
	}
}
