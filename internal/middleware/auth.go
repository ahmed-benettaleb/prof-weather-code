package middleware

import (
	"net/http"
	"strings"

	"golang-gin-api/internal/models"
	"golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware creates an authentication middleware
func AuthMiddleware(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"UNAUTHORIZED",
				"Authorization header is required",
				nil,
			))
			c.Abort()
			return
		}

		// Check if the header starts with "Bearer "
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"INVALID_TOKEN_FORMAT",
				"Authorization header must start with 'Bearer '",
				nil,
			))
			c.Abort()
			return
		}

		// Extract the token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"MISSING_TOKEN",
				"Token is missing",
				nil,
			))
			c.Abort()
			return
		}

		// Validate the token
		claims, err := jwtManager.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"INVALID_TOKEN",
				"Invalid or expired token",
				err.Error(),
			))
			c.Abort()
			return
		}

		// Set user information in the context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// RequireRole creates a middleware that requires a specific role
func RequireRole(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"UNAUTHORIZED",
				"User role not found in context",
				nil,
			))
			c.Abort()
			return
		}

		userRole, ok := role.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
				"INTERNAL_ERROR",
				"Invalid role type in context",
				nil,
			))
			c.Abort()
			return
		}

		if userRole != requiredRole && userRole != "admin" {
			c.JSON(http.StatusForbidden, models.NewErrorResponse(
				"FORBIDDEN",
				"Insufficient permissions",
				map[string]string{
					"required": requiredRole,
					"current":  userRole,
				},
			))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyRole creates a middleware that requires any of the specified roles
func RequireAnyRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"UNAUTHORIZED",
				"User role not found in context",
				nil,
			))
			c.Abort()
			return
		}

		userRole, ok := role.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
				"INTERNAL_ERROR",
				"Invalid role type in context",
				nil,
			))
			c.Abort()
			return
		}

		// Admin always has access
		if userRole == "admin" {
			c.Next()
			return
		}

		// Check if user has any of the required roles
		for _, requiredRole := range roles {
			if userRole == requiredRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			"FORBIDDEN",
			"Insufficient permissions",
			map[string]interface{}{
				"required": roles,
				"current":  userRole,
			},
		))
		c.Abort()
	}
}

// OptionalAuth creates an optional authentication middleware
func OptionalAuth(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.Next()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			c.Next()
			return
		}

		claims, err := jwtManager.ValidateToken(tokenString)
		if err != nil {
			c.Next()
			return
		}

		// Set user information in the context if token is valid
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		c.Next()
	}
}
