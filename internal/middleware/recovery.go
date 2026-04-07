package middleware

import (
	"ASP/internal/global"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				msg := strings.ToLower(strings.TrimSpace(toString(r)))
				broken := strings.Contains(msg, "broken pipe") || strings.Contains(msg, "connection reset by peer")

				reqID := c.Request.Header.Get("X-Request-ID")
				if reqID == "" {
					reqID = strconv.FormatInt(time.Now().UnixNano(), 10)
				}

				logger := global.Log
				if logger == nil {
					logger = zap.NewNop()
				}
				logger.Error("panic recovered",
					zap.Any("error", r),
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.String("client_ip", c.ClientIP()),
					zap.String("user_agent", c.Request.UserAgent()),
					zap.String("request_id", reqID),
					zap.String("stack", string(debug.Stack())),
				)

				if broken {
					c.Abort()
					return
				}

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":       500,
					"msg":        "Internal Server Error",
					"request_id": reqID,
				})
			}
		}()
		c.Next()
	}
}

func toString(v interface{}) string {
	switch x := v.(type) {
	case string:
		return x
	case error:
		return x.Error()
	default:
		return ""
	}
}
