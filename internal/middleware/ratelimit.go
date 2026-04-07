package middleware

import (
	"ASP/internal/global"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type IPRateLimiter struct {
	ips   sync.Map
	limit rate.Limit
	burst int
	mu    sync.Mutex
}

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// NewIPRateLimiter 创建一个新的 IP 限流器
func NewIPRateLimiter(r rate.Limit, b int) *IPRateLimiter {
	i := &IPRateLimiter{
		limit: r,
		burst: b,
	}

	// 启动后台清理协程
	go i.cleanupVisitors()

	return i
}

// AddLimiter 添加限流器 (如果不存在)
func (i *IPRateLimiter) AddLimiter(ip string) *rate.Limiter {
	// 尝试加载
	if v, ok := i.ips.Load(ip); ok {
		c := v.(*client)
		c.lastSeen = time.Now()
		return c.limiter
	}

	// 创建新的
	limiter := rate.NewLimiter(i.limit, i.burst)

	// 再次检查以防并发写入
	i.mu.Lock()
	defer i.mu.Unlock()

	if v, ok := i.ips.Load(ip); ok {
		c := v.(*client)
		c.lastSeen = time.Now()
		return c.limiter
	}

	i.ips.Store(ip, &client{
		limiter:  limiter,
		lastSeen: time.Now(),
	})

	return limiter
}

// GetLimiter 获取限流器
func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	return i.AddLimiter(ip)
}

// cleanupVisitors 定期清理过期的 IP
func (i *IPRateLimiter) cleanupVisitors() {
	for {
		time.Sleep(time.Minute)

		i.ips.Range(func(key, value interface{}) bool {
			c := value.(*client)
			// 如果超过 3 分钟没有访问，则删除
			if time.Since(c.lastSeen) > 3*time.Minute {
				i.ips.Delete(key)
			}
			return true
		})
	}
}

// RateLimit 限流中间件
func RateLimit() gin.HandlerFunc {
	cfg := global.Config.RateLimit
	if !cfg.Enable {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	limiter := NewIPRateLimiter(rate.Limit(cfg.Limit), cfg.Burst)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		l := limiter.GetLimiter(ip)

		if !l.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code": http.StatusTooManyRequests,
				"msg":  "Too many requests",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
