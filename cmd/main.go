package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang-gin-api/internal/auth"
	"golang-gin-api/internal/config"
	"golang-gin-api/internal/database"
	"golang-gin-api/internal/handlers"
	"golang-gin-api/internal/middleware"
	"golang-gin-api/internal/services"
	"golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	// Set Gin mode
	gin.SetMode(cfg.Server.GinMode)

	// Initialize database
	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Error closing database connection: %v", err)
		}
	}()

	// Initialize JWT manager
	jwtManager := utils.NewJWTManager(cfg)

	// Initialize services
	userService := services.NewUserService(db, cfg)
	productService := services.NewProductService(db)
	orderService := services.NewOrderService(db, productService)
	weatherService := services.NewWeatherService(cfg)
	authService := auth.NewAuthService(userService, jwtManager, cfg)

	// Initialize handlers
	h := handlers.NewHandlers(cfg, userService, productService, orderService, weatherService, authService)

	// Setup router
	router := setupRouter(cfg, h, jwtManager)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on %s:%s", cfg.Server.Host, cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// setupRouter configures and returns the Gin router
func setupRouter(cfg *config.Config, h *handlers.Handlers, jwtManager *utils.JWTManager) *gin.Engine {
	router := gin.New()

	// Global middleware
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.SecurityHeadersMiddleware())
	router.Use(middleware.CORSMiddleware(cfg))
	router.Use(middleware.RateLimitMiddleware(cfg))
	router.Use(gin.Recovery())

	// Health check endpoint (no authentication required)
	router.GET("/health", h.Health)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes (no authentication required)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
			auth.POST("/refresh", h.RefreshToken)
		}

		// Weather routes (no authentication required for basic access)
		weather := v1.Group("/weather")
		{
			weather.GET("/current", h.GetCurrentWeather)
			weather.GET("/current/city", h.GetWeatherByCity)
			weather.GET("/current/coordinates", h.GetWeatherByCoordinates)
			weather.GET("/forecast", h.GetWeatherForecast)
			weather.GET("/forecast/city", h.GetWeatherForecastByCity)
			weather.GET("/forecast/coordinates", h.GetWeatherForecastByCoordinates)
			weather.GET("/cities/search", h.SearchCities)
			weather.POST("/multiple", h.GetWeatherMultiple)
			weather.GET("/history", h.GetWeatherHistory)
			weather.GET("/alerts", h.GetWeatherAlerts)
		}

		// Protected routes (authentication required)
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			// User profile routes
			profile := protected.Group("/profile")
			{
				profile.GET("", h.GetProfile)
				profile.PUT("", h.UpdateProfile)
				profile.POST("/change-password", h.ChangePassword)
				profile.POST("/regenerate-api-key", h.RegenerateAPIKey)
			}

			// User orders
			orders := protected.Group("/orders")
			{
				orders.POST("", h.CreateOrder)
				orders.GET("", h.GetUserOrders)
				orders.GET("/:id", h.GetOrder)
				orders.PUT("/:id", h.UpdateOrder)
				orders.DELETE("/:id", h.CancelOrder)
				orders.GET("/number/:number", h.GetOrderByNumber)
			}

			// Products (read access for authenticated users)
			products := protected.Group("/products")
			{
				products.GET("", h.ListProducts)
				products.GET("/search", h.SearchProducts)
				products.GET("/categories", h.GetCategories)
				products.GET("/brands", h.GetBrands)
				products.GET("/:id", h.GetProduct)
				products.GET("/sku/:sku", h.GetProductBySKU)
				products.GET("/category/:category", h.GetProductsByCategory)
				products.GET("/brand/:brand", h.GetProductsByBrand)
			}
		}

		// Admin routes (admin role required)
		admin := v1.Group("/admin")
		admin.Use(middleware.AuthMiddleware(jwtManager))
		admin.Use(middleware.RequireRole("admin"))
		{
			// User management
			users := admin.Group("/users")
			{
				users.POST("", h.CreateUser)
				users.GET("", h.ListUsers)
				users.GET("/:id", h.GetUser)
				users.PUT("/:id", h.UpdateUser)
				users.DELETE("/:id", h.DeleteUser)
				users.GET("/username/:username", h.GetUserByUsername)
				users.GET("/email", h.GetUserByEmail)
				users.POST("/:id/regenerate-api-key", h.RegenerateAPIKey)
			}

			// Product management
			products := admin.Group("/products")
			{
				products.POST("", h.CreateProduct)
				products.PUT("/:id", h.UpdateProduct)
				products.DELETE("/:id", h.DeleteProduct)
				products.POST("/:id/stock", h.UpdateStock)
			}

			// Order management
			orders := admin.Group("/orders")
			{
				orders.GET("", h.ListOrders)
				orders.GET("/stats", h.GetOrderStats)
				orders.GET("/:id", h.GetOrder)
				orders.PUT("/:id", h.UpdateOrder)
				orders.DELETE("/:id", h.CancelOrder)
			}
		}
	}

	// API documentation route
	router.GET("/docs", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "API Documentation",
			"version": "1.0.0",
			"endpoints": gin.H{
				"health":      "GET /health",
				"auth":        "POST /api/v1/auth/{register,login,refresh}",
				"weather":     "GET /api/v1/weather/*",
				"profile":     "GET,PUT /api/v1/profile",
				"orders":      "GET,POST,PUT,DELETE /api/v1/orders/*",
				"products":    "GET /api/v1/products/*",
				"admin":       "* /api/v1/admin/*",
			},
		})
	})

	return router
}
