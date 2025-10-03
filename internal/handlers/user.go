package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"golang-gin-api/internal/models"
	"golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CreateUser handles user creation (admin only)
func (h *Handlers) CreateUser(c *gin.Context) {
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

	user, err := h.userService.CreateUser(ctx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"USER_CREATION_FAILED",
			"Failed to create user",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("User created successfully", user.ToResponse()))
}

// GetUser handles getting a user by ID
func (h *Handlers) GetUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid user ID",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.GetUserByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"USER_NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User retrieved successfully", user.ToResponse()))
}

// UpdateUser handles updating a user
func (h *Handlers) UpdateUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid user ID",
			err.Error(),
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

	user, err := h.userService.UpdateUser(ctx, id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"UPDATE_FAILED",
			"Failed to update user",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User updated successfully", user.ToResponse()))
}

// DeleteUser handles deleting a user
func (h *Handlers) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid user ID",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = h.userService.DeleteUser(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"DELETE_FAILED",
			"Failed to delete user",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User deleted successfully", nil))
}

// ListUsers handles listing users with pagination
func (h *Handlers) ListUsers(c *gin.Context) {
	page, limit := h.getPaginationParams(c)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	users, total, err := h.userService.ListUsers(ctx, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"LIST_FAILED",
			"Failed to list users",
			err.Error(),
		))
		return
	}

	// Convert to response format
	var userResponses []*models.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, user.ToResponse())
	}

	// Calculate pagination
	pagination := models.CalculatePagination(page, limit, total)

	response := models.NewPaginatedResponse("Users retrieved successfully", userResponses, pagination)
	c.JSON(http.StatusOK, response)
}

// RegenerateAPIKey handles API key regeneration
func (h *Handlers) RegenerateAPIKey(c *gin.Context) {
	// Check if user is regenerating their own API key or admin is doing it
	idParam := c.Param("id")
	var targetUserID primitive.ObjectID
	var err error

	if idParam != "" {
		// Admin regenerating another user's API key
		targetUserID, err = utils.ParseObjectID(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				"INVALID_ID",
				"Invalid user ID",
				err.Error(),
			))
			return
		}
	} else {
		// User regenerating their own API key
		targetUserID, err = h.getUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"UNAUTHORIZED",
				"User not authenticated",
				err.Error(),
			))
			return
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	apiKey, err := h.userService.RegenerateAPIKey(ctx, targetUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"API_KEY_REGENERATION_FAILED",
			"Failed to regenerate API key",
			err.Error(),
		))
		return
	}

	response := map[string]string{
		"api_key": apiKey,
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("API key regenerated successfully", response))
}

// GetUserByUsername handles getting a user by username
func (h *Handlers) GetUserByUsername(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_USERNAME",
			"Username is required",
			nil,
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.GetUserByUsername(ctx, username)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"USER_NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User retrieved successfully", user.ToResponse()))
}

// GetUserByEmail handles getting a user by email (admin only)
func (h *Handlers) GetUserByEmail(c *gin.Context) {
	email := c.Query("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_EMAIL",
			"Email parameter is required",
			nil,
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.GetUserByEmail(ctx, email)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"USER_NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User retrieved successfully", user.ToResponse()))
}
