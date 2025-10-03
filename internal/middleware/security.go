package middleware

import (
	"net/http"

	"golang-gin-api/internal/models"

	"github.com/gin-gonic/gin"
)

// SecurityHeadersMiddleware adds security headers to responses
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Prevent MIME type sniffing
		c.Header("X-Content-Type-Options", "nosniff")
		
		// Prevent clickjacking
		c.Header("X-Frame-Options", "DENY")
		
		// Enable XSS protection
		c.Header("X-XSS-Protection", "1; mode=block")
		
		// Enforce HTTPS (only in production)
		if gin.Mode() == gin.ReleaseMode {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		
		// Content Security Policy
		c.Header("Content-Security-Policy", "default-src 'self'")
		
		// Referrer Policy
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		
		// Permissions Policy
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		c.Next()
	}
}

// APIKeyMiddleware validates API key authentication
func APIKeyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"MISSING_API_KEY",
				"API key is required",
				nil,
			))
			c.Abort()
			return
		}

		// TODO: Validate API key against database
		// For now, we'll just check if it's not empty
		// In a real application, you would validate against stored API keys

		c.Set("api_key", apiKey)
		c.Next()
	}
}

// ValidateContentTypeMiddleware validates request content type
func ValidateContentTypeMiddleware(allowedTypes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			contentType := c.GetHeader("Content-Type")
			
			if contentType == "" {
				c.JSON(http.StatusBadRequest, models.NewErrorResponse(
					"MISSING_CONTENT_TYPE",
					"Content-Type header is required",
					nil,
				))
				c.Abort()
				return
			}

			// Check if content type is allowed
			allowed := false
			for _, allowedType := range allowedTypes {
				if contentType == allowedType {
					allowed = true
					break
				}
			}

			if !allowed {
				c.JSON(http.StatusUnsupportedMediaType, models.NewErrorResponse(
					"UNSUPPORTED_MEDIA_TYPE",
					"Unsupported content type",
					map[string]interface{}{
						"provided": contentType,
						"allowed":  allowedTypes,
					},
				))
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// IPWhitelistMiddleware restricts access to whitelisted IP addresses
func IPWhitelistMiddleware(whitelist []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		
		// Check if IP is in whitelist
		allowed := false
		for _, ip := range whitelist {
			if ip == clientIP || ip == "*" {
				allowed = true
				break
			}
		}

		if !allowed {
			c.JSON(http.StatusForbidden, models.NewErrorResponse(
				"IP_NOT_ALLOWED",
				"Your IP address is not allowed to access this resource",
				map[string]string{
					"ip": clientIP,
				},
			))
			c.Abort()
			return
		}

		c.Next()
	}
}
