package middleware

import (
	"ASP/internal/global"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func LLMLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := global.Config.LLM.DailyLimit
		if limit <= 0 {
			c.Next()
			return
		}

		userIDVal, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		userID := userIDVal.(uint)

		today := time.Now().Format("2006-01-02")
		key := fmt.Sprintf("llm:limit:user:%d:%s", userID, today)

		count, err := global.Redis.Get(c.Request.Context(), key).Int()
		if err != nil && err != redis.Nil {
			// Redis error, allow open but log error
			global.Log.Error("Rate limit Redis error", zap.Error(err))
			c.Next()
			return
		}

		if count >= limit {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Daily LLM request limit exceeded"})
			c.Abort()
			return
		}

		c.Next()

		// Increment if request was successful (200 OK)
		if c.Writer.Status() == http.StatusOK {
			pipeline := global.Redis.Pipeline()
			pipeline.Incr(c.Request.Context(), key)
			pipeline.Expire(c.Request.Context(), key, 24*time.Hour)
			_, execErr := pipeline.Exec(c.Request.Context())
			if execErr != nil {
				global.Log.Error("Rate limit increment failed", zap.Error(execErr))
			}
		}
	}
}
