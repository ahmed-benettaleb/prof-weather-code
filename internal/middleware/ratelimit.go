package middleware

import (
	"net/http"
	"sync"
	"time"

	"golang-gin-api/internal/config"
	"golang-gin-api/internal/models"

	"github.com/gin-gonic/gin"
)

// RateLimiter represents a rate limiter
type RateLimiter struct {
	visitors map[string]*Visitor
	mu       sync.RWMutex
	rate     int
	burst    int
}

// Visitor represents a visitor with rate limiting information
type Visitor struct {
	limiter  *TokenBucket
	lastSeen time.Time
}

// TokenBucket implements a token bucket algorithm for rate limiting
type TokenBucket struct {
	tokens    int
	capacity  int
	refillRate int
	lastRefill time.Time
	mu        sync.Mutex
}

// NewTokenBucket creates a new token bucket
func NewTokenBucket(capacity, refillRate int) *TokenBucket {
	return &TokenBucket{
		tokens:     capacity,
		capacity:   capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)
	
	// Refill tokens based on elapsed time
	tokensToAdd := int(elapsed.Minutes()) * tb.refillRate
	if tokensToAdd > 0 {
		tb.tokens += tokensToAdd
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.lastRefill = now
	}

	// Check if we have tokens available
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}

	return false
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(cfg *config.Config) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*Visitor),
		rate:     cfg.RateLimit.RequestsPerMinute,
		burst:    cfg.RateLimit.Burst,
	}

	// Start cleanup goroutine
	go rl.cleanupVisitors()

	return rl
}

// getVisitor gets or creates a visitor
func (rl *RateLimiter) getVisitor(ip string) *Visitor {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	visitor, exists := rl.visitors[ip]
	if !exists {
		visitor = &Visitor{
			limiter:  NewTokenBucket(rl.burst, rl.rate),
			lastSeen: time.Now(),
		}
		rl.visitors[ip] = visitor
	}

	visitor.lastSeen = time.Now()
	return visitor
}

// cleanupVisitors removes old visitors
func (rl *RateLimiter) cleanupVisitors() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rl.mu.Lock()
			for ip, visitor := range rl.visitors {
				if time.Since(visitor.lastSeen) > 3*time.Minute {
					delete(rl.visitors, ip)
				}
			}
			rl.mu.Unlock()
		}
	}
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(cfg *config.Config) gin.HandlerFunc {
	limiter := NewRateLimiter(cfg)

	return func(c *gin.Context) {
		// Get client IP
		ip := c.ClientIP()
		
		// Get visitor
		visitor := limiter.getVisitor(ip)

		// Check if request is allowed
		if !visitor.limiter.Allow() {
			c.Header("X-RateLimit-Limit", string(rune(limiter.rate)))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", string(rune(time.Now().Add(time.Minute).Unix())))

			c.JSON(http.StatusTooManyRequests, models.NewErrorResponse(
				"RATE_LIMIT_EXCEEDED",
				"Rate limit exceeded. Please try again later.",
				map[string]interface{}{
					"limit":     limiter.rate,
					"window":    "1 minute",
					"retry_after": 60,
				},
			))
			c.Abort()
			return
		}

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", string(rune(limiter.rate)))
		c.Header("X-RateLimit-Remaining", string(rune(visitor.limiter.tokens)))

		c.Next()
	}
}

// APIKeyRateLimitMiddleware creates a rate limiting middleware for API keys
func APIKeyRateLimitMiddleware(cfg *config.Config) gin.HandlerFunc {
	limiter := NewRateLimiter(cfg)

	return func(c *gin.Context) {
		// Get API key from header
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			// If no API key, use IP-based rate limiting
			ip := c.ClientIP()
			visitor := limiter.getVisitor(ip)

			if !visitor.limiter.Allow() {
				c.JSON(http.StatusTooManyRequests, models.NewErrorResponse(
					"RATE_LIMIT_EXCEEDED",
					"Rate limit exceeded. Please try again later.",
					nil,
				))
				c.Abort()
				return
			}
		} else {
			// Use API key-based rate limiting
			visitor := limiter.getVisitor(apiKey)

			if !visitor.limiter.Allow() {
				c.JSON(http.StatusTooManyRequests, models.NewErrorResponse(
					"RATE_LIMIT_EXCEEDED",
					"API key rate limit exceeded. Please try again later.",
					nil,
				))
				c.Abort()
				return
			}
		}

		c.Next()
	}
}
