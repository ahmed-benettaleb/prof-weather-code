package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"golang-gin-api/internal/auth"
	"golang-gin-api/internal/config"
	"golang-gin-api/internal/models"
	"golang-gin-api/internal/services"
	"golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Handlers contains all the handler dependencies
type Handlers struct {
	config         *config.Config
	userService    *services.UserService
	productService *services.ProductService
	orderService   *services.OrderService
	weatherService *services.WeatherService
	authService    *auth.AuthService
}

// NewHandlers creates a new handlers instance
func NewHandlers(
	cfg *config.Config,
	userService *services.UserService,
	productService *services.ProductService,
	orderService *services.OrderService,
	weatherService *services.WeatherService,
	authService *auth.AuthService,
) *Handlers {
	return &Handlers{
		config:         cfg,
		userService:    userService,
		productService: productService,
		orderService:   orderService,
		weatherService: weatherService,
		authService:    authService,
	}
}

// Health handles health check requests
func (h *Handlers) Health(c *gin.Context) {
	response := &models.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
		Services: map[string]string{
			"database": "connected",
			"weather":  "available",
		},
		Uptime: "running",
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Service is healthy", response))
}

// Register handles user registration
func (h *Handlers) Register(c *gin.Context) {
	var req models.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	response, err := h.authService.Register(ctx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"REGISTRATION_FAILED",
			"Failed to register user",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("User registered successfully", response))
}

// Login handles user login
func (h *Handlers) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	response, err := h.authService.Login(ctx, &req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"LOGIN_FAILED",
			"Failed to login",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Login successful", response))
}

// RefreshToken handles token refresh
func (h *Handlers) RefreshToken(c *gin.Context) {
	var req models.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	response, err := h.authService.RefreshToken(ctx, &req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"TOKEN_REFRESH_FAILED",
			"Failed to refresh token",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Token refreshed successfully", response))
}

// GetProfile handles getting user profile
func (h *Handlers) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"UNAUTHORIZED",
			"User not authenticated",
			nil,
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.GetUserByID(ctx, userID.(primitive.ObjectID))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"USER_NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Profile retrieved successfully", user.ToResponse()))
}

// UpdateProfile handles updating user profile
func (h *Handlers) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"UNAUTHORIZED",
			"User not authenticated",
			nil,
		))
		return
	}

	var req models.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.UpdateUser(ctx, userID.(primitive.ObjectID), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"UPDATE_FAILED",
			"Failed to update profile",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Profile updated successfully", user.ToResponse()))
}

// ChangePassword handles password change
func (h *Handlers) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"UNAUTHORIZED",
			"User not authenticated",
			nil,
		))
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := h.authService.ChangePassword(ctx, userID.(primitive.ObjectID).Hex(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"PASSWORD_CHANGE_FAILED",
			"Failed to change password",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Password changed successfully", nil))
}

// GetCurrentWeather handles current weather requests
func (h *Handlers) GetCurrentWeather(c *gin.Context) {
	var req models.WeatherRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request parameters",
			err.Error(),
		))
		return
	}

	// Validate request
	if err := h.weatherService.ValidateWeatherRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid weather request",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	weather, err := h.weatherService.GetCurrentWeather(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"WEATHER_API_ERROR",
			"Failed to get weather data",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Weather data retrieved successfully", weather))
}

// GetWeatherForecast handles weather forecast requests
func (h *Handlers) GetWeatherForecast(c *gin.Context) {
	var req models.ForecastRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request parameters",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	forecast, err := h.weatherService.GetWeatherForecast(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"WEATHER_API_ERROR",
			"Failed to get forecast data",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Forecast data retrieved successfully", forecast))
}

// Helper function to get pagination parameters
func (h *Handlers) getPaginationParams(c *gin.Context) (int, int) {
	page := utils.ParseInt(c.DefaultQuery("page", "1"), 1)
	limit := utils.ParseInt(c.DefaultQuery("limit", "10"), 10)
	
	// Ensure minimum values
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	
	return page, limit
}

// Helper function to get user ID from context
func (h *Handlers) getUserID(c *gin.Context) (primitive.ObjectID, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return primitive.NilObjectID, fmt.Errorf("user not authenticated")
	}
	
	id, ok := userID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, fmt.Errorf("invalid user ID type")
	}
	
	return id, nil
}
