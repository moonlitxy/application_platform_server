package middleware

import (
	"application_operation_platform/global"
	"application_operation_platform/utilsTools/jwts"
	"application_operation_platform/utilsTools/res"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// OAuthAuthMiddleware 是一个用于验证 JWT 和 OAuth Access Token 的中间件
func OAuthAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求头中获取 JWT
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			res.FailWithMsg("Authorization header is required", c)
			c.Abort()
			return
		}

		// 检查JWT格式
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			res.FailWithMsg("Authorization header format must be Bearer {token}", c)
			c.Abort()
			return
		}

		jwtToken := parts[1]

		// 2. 解析并验证 JWT
		claims, err := jwts.ParseToken(jwtToken)
		if err != nil {
			res.FailWithMsg(fmt.Sprintf("Invalid JWT: %s", err.Error()), c)
			c.Abort()
			return
		}

		// 3. 从 JWT 中提取 UserID
		userID := claims.UserID

		// 4. 使用 UserID 从 Redis 中获取对应的 OAuth Access Token
		oAuthAccessToken, err := global.Redis.Get(c, fmt.Sprintf("oauth_access_token:%s", userID)).Result()
		if err != nil {
			// 如果Redis中没有Access Token，说明OAuth会话已过期或不存在
			global.Log.Errorf("从Redis获取OAuth Access Token失败: %v", err)
			res.FailWithMsg("OAuth session expired or not found", c)
			c.Abort()
			return
		}

		// 5. 将 UserID 和 OAuth Access Token 存储到 gin.Context 中
		c.Set("userID", userID)
		c.Set("oauthAccessToken", oAuthAccessToken)

		c.Next()
	}
}