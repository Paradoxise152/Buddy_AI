package middleware

import (
	"net/http"
	"strings"

	"ASP/internal/global"
	"ASP/pkg/jwt"

	"github.com/gin-gonic/gin"
)

// JWTAuth JWT鉴权中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "Authorization header is missing",
			})
			c.Abort()
			return
		}

		// 2. 解析 Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		if global.JWTBlocklist != nil && global.JWTBlocklist.IsBlocked(parts[1]) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "Token has been revoked",
			})
			c.Abort()
			return
		}

		j := jwt.NewJWT(global.Config.JWT.Secret, global.Config.JWT.Expire, global.Config.JWT.Issuer)
		claims, err := j.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "Invalid or expired token",
			})
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}
