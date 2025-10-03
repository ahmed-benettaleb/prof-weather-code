package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang-gin-api/internal/auth"
	"golang-gin-api/internal/config"
	"golang-gin-api/internal/database"
	"golang-gin-api/internal/handlers"
	"golang-gin-api/internal/middleware"
	"golang-gin-api/internal/models"
	"golang-gin-api/internal/services"
	"golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestConfig holds test configuration
type TestConfig struct {
	Config         *config.Config
	DB             *database.Database
	UserService    *services.UserService
	ProductService *services.ProductService
	OrderService   *services.OrderService
	WeatherService *services.WeatherService
	AuthService    *auth.AuthService
	JWTManager     *utils.JWTManager
	Handlers       *handlers.Handlers
	Router         *gin.Engine
}

// SetupTestEnvironment sets up the test environment
func SetupTestEnvironment(t *testing.T) *TestConfig {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create test configuration
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port:    "8080",
			Host:    "localhost",
			GinMode: "test",
		},
		Database: config.DatabaseConfig{
			URI:      "mongodb://localhost:27017",
			Database: "golang_gin_api_test",
			Timeout:  10,
		},
		JWT: config.JWTConfig{
			Secret:                "test-secret-key",
			ExpirationHours:       24,
			RefreshExpirationHours: 168,
		},
		OpenWeather: config.OpenWeatherConfig{
			APIKey:  "test-api-key",
			BaseURL: "https://api.openweathermap.org/data/2.5",
		},
		RateLimit: config.RateLimitConfig{
			RequestsPerMinute: 100,
			Burst:             10,
		},
		CORS: config.CORSConfig{
			AllowedOrigins: []string{"*"},
			AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		},
		Security: config.SecurityConfig{
			BcryptCost:   4, // Lower cost for faster tests
			APIKeyLength: 32,
		},
		Logging: config.LoggingConfig{
			Level:  "error", // Reduce log noise in tests
			Format: "json",
		},
	}

	// Initialize database (use in-memory or test database)
	db, err := database.New(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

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
	router := setupTestRouter(cfg, h, jwtManager)

	return &TestConfig{
		Config:         cfg,
		DB:             db,
		UserService:    userService,
		ProductService: productService,
		OrderService:   orderService,
		WeatherService: weatherService,
		AuthService:    authService,
		JWTManager:     jwtManager,
		Handlers:       h,
		Router:         router,
	}
}

// setupTestRouter configures the test router
func setupTestRouter(cfg *config.Config, h *handlers.Handlers, jwtManager *utils.JWTManager) *gin.Engine {
	router := gin.New()

	// Minimal middleware for testing
	router.Use(middleware.RequestIDMiddleware())
	router.Use(gin.Recovery())

	// Health check
	router.GET("/health", h.Health)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
			auth.POST("/refresh", h.RefreshToken)
		}

		// Weather routes
		weather := v1.Group("/weather")
		{
			weather.GET("/current", h.GetCurrentWeather)
			weather.GET("/forecast", h.GetWeatherForecast)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			// Profile routes
			profile := protected.Group("/profile")
			{
				profile.GET("", h.GetProfile)
				profile.PUT("", h.UpdateProfile)
				profile.POST("/change-password", h.ChangePassword)
			}

			// Products
			products := protected.Group("/products")
			{
				products.GET("", h.ListProducts)
				products.GET("/:id", h.GetProduct)
			}

			// Orders
			orders := protected.Group("/orders")
			{
				orders.POST("", h.CreateOrder)
				orders.GET("", h.GetUserOrders)
				orders.GET("/:id", h.GetOrder)
			}
		}

		// Admin routes
		admin := v1.Group("/admin")
		admin.Use(middleware.AuthMiddleware(jwtManager))
		admin.Use(middleware.RequireRole("admin"))
		{
			users := admin.Group("/users")
			{
				users.POST("", h.CreateUser)
				users.GET("", h.ListUsers)
				users.GET("/:id", h.GetUser)
			}

			products := admin.Group("/products")
			{
				products.POST("", h.CreateProduct)
				products.PUT("/:id", h.UpdateProduct)
				products.DELETE("/:id", h.DeleteProduct)
			}
		}
	}

	return router
}

// CleanupTestEnvironment cleans up the test environment
func (tc *TestConfig) CleanupTestEnvironment(t *testing.T) {
	// Clean up database collections
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collections := []string{"users", "products", "orders"}
	for _, collection := range collections {
		if err := tc.DB.GetCollection(collection).Drop(ctx); err != nil {
			t.Logf("Warning: Failed to drop collection %s: %v", collection, err)
		}
	}

	// Close database connection
	if err := tc.DB.Close(); err != nil {
		t.Logf("Warning: Failed to close database connection: %v", err)
	}
}

// CreateTestUser creates a test user and returns the user and token
func (tc *TestConfig) CreateTestUser(t *testing.T, role string) (*models.User, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req := &models.UserCreateRequest{
		Username:  fmt.Sprintf("testuser_%d", time.Now().UnixNano()),
		Email:     fmt.Sprintf("test_%d@example.com", time.Now().UnixNano()),
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
		Role:      role,
	}

	user, err := tc.UserService.CreateUser(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, user)

	// Generate token
	token, err := tc.JWTManager.GenerateAccessToken(user.ID, user.Username, user.Email, user.Role)
	assert.NoError(t, err)

	return user, token
}

// CreateTestProduct creates a test product
func (tc *TestConfig) CreateTestProduct(t *testing.T, createdBy primitive.ObjectID) *models.Product {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req := &models.ProductCreateRequest{
		Name:        fmt.Sprintf("Test Product %d", time.Now().UnixNano()),
		Description: "Test product description",
		Price:       99.99,
		Category:    "Electronics",
		Brand:       "TestBrand",
		SKU:         fmt.Sprintf("TEST-%d", time.Now().UnixNano()),
		Stock:       100,
		Tags:        []string{"test", "electronics"},
		Images:      []string{"image1.jpg", "image2.jpg"},
	}

	product, err := tc.ProductService.CreateProduct(ctx, req, createdBy)
	assert.NoError(t, err)
	assert.NotNil(t, product)

	return product
}

// MakeRequest makes an HTTP request to the test server
func (tc *TestConfig) MakeRequest(method, url string, body interface{}, token string) *httptest.ResponseRecorder {
	var reqBody []byte
	if body != nil {
		reqBody, _ = json.Marshal(body)
	}

	req, _ := http.NewRequest(method, url, bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	tc.Router.ServeHTTP(w, req)

	return w
}

// ParseResponse parses the response body into the given interface
func ParseResponse(t *testing.T, w *httptest.ResponseRecorder, v interface{}) {
	err := json.Unmarshal(w.Body.Bytes(), v)
	assert.NoError(t, err)
}

// AssertSuccessResponse asserts that the response is successful
func AssertSuccessResponse(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int) *models.APIResponse {
	assert.Equal(t, expectedStatus, w.Code)
	
	var response models.APIResponse
	ParseResponse(t, w, &response)
	
	assert.True(t, response.Success)
	assert.Nil(t, response.Error)
	
	return &response
}

// AssertErrorResponse asserts that the response is an error
func AssertErrorResponse(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int, expectedCode string) *models.APIResponse {
	assert.Equal(t, expectedStatus, w.Code)
	
	var response models.APIResponse
	ParseResponse(t, w, &response)
	
	assert.False(t, response.Success)
	assert.NotNil(t, response.Error)
	assert.Equal(t, expectedCode, response.Error.Code)
	
	return &response
}

// AssertPaginatedResponse asserts that the response is paginated
func AssertPaginatedResponse(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int) *models.PaginatedResponse {
	assert.Equal(t, expectedStatus, w.Code)
	
	var response models.PaginatedResponse
	ParseResponse(t, w, &response)
	
	assert.True(t, response.Success)
	assert.NotNil(t, response.Pagination)
	
	return &response
}
