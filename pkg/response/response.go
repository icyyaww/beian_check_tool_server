package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构（兼容 Ant Design Pro）
type Response struct {
	Success      bool        `json:"success"`
	Data         interface{} `json:"data,omitempty"`
	ErrorCode    string      `json:"errorCode,omitempty"`
	ErrorMessage string      `json:"errorMessage,omitempty"`
	Total        int64       `json:"total,omitempty"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

// SuccessWithTotal 成功响应（带分页）
func SuccessWithTotal(c *gin.Context, data interface{}, total int64) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
		Total:   total,
	})
}

// Error 错误响应
func Error(c *gin.Context, code string, message string) {
	c.JSON(http.StatusOK, Response{
		Success:      false,
		ErrorCode:    code,
		ErrorMessage: message,
	})
}

// Unauthorized 未授权响应
func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response{
		Success:      false,
		ErrorCode:    "401",
		ErrorMessage: message,
	})
}

// Forbidden 禁止访问响应
func Forbidden(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, Response{
		Success:      false,
		ErrorCode:    "403",
		ErrorMessage: message,
	})
}
