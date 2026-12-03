package middleware

import (
	"time"

	"blog/logger"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const RequestIDKey = "X-Request-ID"

// Logger 日志中间件（Zap 结构化版本）
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 生成或获取请求 ID
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set(RequestIDKey, requestID)
		c.Header(RequestIDKey, requestID)

		// 2. 记录开始时间
		startTime := time.Now()

		// 3. 处理请求
		c.Next()

		// 4. 计算耗时
		duration := time.Since(startTime)

		// 5. 获取响应信息
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		userAgent := c.Request.UserAgent()

		// 6. 构建日志字段
		fields := []zap.Field{
			zap.String("request_id", requestID),
			zap.String("method", method),
			zap.String("path", path),
			zap.String("query", query),
			zap.Int("status", statusCode),
			zap.Duration("duration", duration),
			zap.String("client_ip", clientIP),
			zap.String("user_agent", userAgent),
		}

		// 7. 添加错误信息
		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("errors", c.Errors.ByType(gin.ErrorTypePrivate).String()))
		}

		// 8. 根据状态码输出不同级别的日志
		log := logger.Log.With(fields...)
		switch {
		case statusCode >= 500:
			log.Error("Server error")
		case statusCode >= 400:
			log.Warn("Client error")
		case duration > 3*time.Second:
			log.Warn("Slow request")
		default:
			log.Info("Request completed")
		}
	}
}

// GetRequestID 从上下文获取请求 ID
func GetRequestID(c *gin.Context) string {
	id, exists := c.Get(RequestIDKey)
	if !exists {
		return ""
	}
	str, ok := id.(string)
	if !ok {
		return ""
	}
	return str
}
