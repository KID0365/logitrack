package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"logitrack/response"

	"github.com/gin-gonic/gin"
)

// Recovery 捕获 Handler 执行期间发生的 panic。
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(
		func(c *gin.Context, recovered any) {
			requestID, _ := c.Get(RequestIDKey)

			logger.Error(
				"panic recovered",
				"request_id", requestID,
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
				"panic", fmt.Sprint(recovered),
				"stack", string(debug.Stack()),
			)

			response.Fail(
				c,
				http.StatusInternalServerError,
				5000,
				"internal server error",
			)
		},
	)
}
