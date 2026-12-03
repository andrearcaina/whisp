package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type clientRate struct {
	startedAt time.Time
	requests  int
}

// RateLimitByClientIP limits requests to maxRequests per window for each client IP.
func RateLimitByClientIP(maxRequests int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	clients := make(map[string]clientRate)

	return func(c *gin.Context) {
		ip := clientIP(c)
		now := time.Now()

		mu.Lock()
		rate := clients[ip]
		if rate.startedAt.IsZero() || now.Sub(rate.startedAt) >= window {
			rate = clientRate{startedAt: now}
		}
		rate.requests++
		clients[ip] = rate
		exceeded := rate.requests > maxRequests
		mu.Unlock()

		if exceeded {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func clientIP(c *gin.Context) string {
	clientIP := c.Request.RemoteAddr
	if forwarded := c.GetHeader("X-Forwarded-For"); forwarded != "" {
		clientIP = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	if host, _, err := net.SplitHostPort(clientIP); err == nil {
		clientIP = host
	}
	return clientIP
}
