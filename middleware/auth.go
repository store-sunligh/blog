package middleware

import (
	"blog/response"
	"net/http"
	"strings"

	"blog/utils"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware JWT 鉴权中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 获取 Authorization 头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "缺少授权 Token",
			})
			return
		}

		// 2. 解析 Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Fail(c, http.StatusUnauthorized, 401, "认证格式错误，需为 Bearer <token>")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. 解析 Token
		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			response.Fail(c, http.StatusUnauthorized, 401, "Token 无效或已过期")
			c.Abort()
			return
		}

		// 4. 将用户信息存入上下文，供后续处理使用
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)

		c.Next()
	}
}

// 辅助函数：从上下文中获取当前登录用户 ID
func GetCurrentUserID(c *gin.Context) uint {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	return userID.(uint)
}
