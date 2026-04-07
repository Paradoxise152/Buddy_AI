package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleClient Role = "client"
	RoleUser   Role = "user"
)

func RequireRole(requiredRole Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := c.Get("role")
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden: role not found"})
			c.Abort()
			return
		}

		userRole, ok := role.(string)
		if !ok || Role(userRole) != requiredRole {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden: insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}
