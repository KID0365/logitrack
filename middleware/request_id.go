package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

const RequestIDKey = "request_id"

// RequestID 为每次 HTTP 请求设置唯一标识。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")

		// 防止客户端传入过长的 Request ID，造成日志污染。
		if requestID == "" || len(requestID) > 64 {
			requestID = generateRequestID()
		}

		c.Set(RequestIDKey, requestID)
		c.Header("X-Request-ID", requestID)

		c.Next()
	}
}

func generateRequestID() string {
	randomBytes := make([]byte, 8)

	if _, err := rand.Read(randomBytes); err == nil {
		return hex.EncodeToString(randomBytes)
	}

	// crypto/rand 极少失败；失败时使用时间生成降级标识。
	return fmt.Sprintf("fallback-%d", time.Now().UnixNano())
}
