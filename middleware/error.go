package middleware

import (
	"blog/apperr"
	"blog/logger"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 如果 Controller 中调用了 c.Error()，这里会捕获到
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			var appErr *apperr.AppError
			if errors.As(err, &appErr) {
				// 1. 记录内部详细错误（包含数据库报错等敏感信息，仅存日志）
				if appErr.Err != nil {
					logger.Log.Error("业务异常",
						zap.Int("status", appErr.Status),
						zap.String("message", appErr.Message),
						zap.Error(appErr.Err),
						zap.String("path", c.Request.URL.Path),
					)
				}
				// 2. 返回给前端安全的提示信息
				c.JSON(appErr.Status, gin.H{
					"code":    appErr.Status,
					"message": appErr.Message,
				})
			} else {
				// 未知系统错误（如 panic 被 recovery 捕获后转为 error）
				logger.Log.Error("系统未知异常", zap.Error(err), zap.String("path", c.Request.URL.Path))
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    500,
					"message": "服务器开小差了，请稍后再试",
				})
			}
		}
	}
}
