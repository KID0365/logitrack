package response

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 是所有接口统一使用的响应结构。
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 返回成功响应。
func Success(
	c *gin.Context,
	httpStatus int,
	data interface{},
) {
	c.JSON(httpStatus, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// Fail 返回失败响应。
func Fail(
	c *gin.Context,
	httpStatus int,
	code int,
	message string,
) {
	c.JSON(httpStatus, Response{
		Code:    code,
		Message: message,
	})
}

// InternalError 记录完整错误，但只向客户端返回通用错误。
func InternalError(
	c *gin.Context,
	err error,
) {
	requestID, _ := c.Get("request_id")

	slog.ErrorContext(
		c.Request.Context(),
		"request processing failed",
		"request_id", requestID,
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
		"error", err,
	)

	Fail(
		c,
		http.StatusInternalServerError,
		5000,
		"internal server error",
	)
}
