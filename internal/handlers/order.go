package handlers

import (
	"context"
	"net/http"
	"time"

	"golang-gin-api/internal/models"
	"golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
)

// CreateOrder handles order creation
func (h *Handlers) CreateOrder(c *gin.Context) {
	var req models.OrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	// Get user ID from context
	userID, err := h.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"UNAUTHORIZED",
			"User not authenticated",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	order, err := h.orderService.CreateOrder(ctx, &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"ORDER_CREATION_FAILED",
			"Failed to create order",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("Order created successfully", order.ToResponse()))
}

// GetOrder handles getting an order by ID
func (h *Handlers) GetOrder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid order ID",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	order, err := h.orderService.GetOrderByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"ORDER_NOT_FOUND",
			"Order not found",
			err.Error(),
		))
		return
	}

	// Check if user can access this order
	userID, _ := h.getUserID(c)
	userRole, _ := c.Get("role")
	
	if userRole != "admin" && order.UserID != userID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			"FORBIDDEN",
			"You don't have permission to access this order",
			nil,
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Order retrieved successfully", order.ToResponse()))
}

// UpdateOrder handles updating an order
func (h *Handlers) UpdateOrder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid order ID",
			err.Error(),
		))
		return
	}

	var req models.OrderUpdateRequest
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

	// Check if order exists and user has permission
	existingOrder, err := h.orderService.GetOrderByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"ORDER_NOT_FOUND",
			"Order not found",
			err.Error(),
		))
		return
	}

	userID, _ := h.getUserID(c)
	userRole, _ := c.Get("role")
	
	if userRole != "admin" && existingOrder.UserID != userID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			"FORBIDDEN",
			"You don't have permission to update this order",
			nil,
		))
		return
	}

	order, err := h.orderService.UpdateOrder(ctx, id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"UPDATE_FAILED",
			"Failed to update order",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Order updated successfully", order.ToResponse()))
}

// CancelOrder handles order cancellation
func (h *Handlers) CancelOrder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid order ID",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Check if order exists and user has permission
	existingOrder, err := h.orderService.GetOrderByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"ORDER_NOT_FOUND",
			"Order not found",
			err.Error(),
		))
		return
	}

	userID, _ := h.getUserID(c)
	userRole, _ := c.Get("role")
	
	if userRole != "admin" && existingOrder.UserID != userID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			"FORBIDDEN",
			"You don't have permission to cancel this order",
			nil,
		))
		return
	}

	err = h.orderService.CancelOrder(ctx, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"CANCEL_FAILED",
			"Failed to cancel order",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Order cancelled successfully", nil))
}

// ListOrders handles listing orders with filtering and pagination
func (h *Handlers) ListOrders(c *gin.Context) {
	var params models.OrderQueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid query parameters",
			err.Error(),
		))
		return
	}

	// Set default values if not provided
	if params.Page == 0 {
		params.Page = 1
	}
	if params.Limit == 0 {
		params.Limit = 10
	}
	if params.SortBy == "" {
		params.SortBy = "created_at"
	}
	if params.SortDir == "" {
		params.SortDir = "desc"
	}

	// If not admin, filter by user ID
	userRole, _ := c.Get("role")
	if userRole != "admin" {
		userID, err := h.getUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"UNAUTHORIZED",
				"User not authenticated",
				err.Error(),
			))
			return
		}
		params.UserID = userID.Hex()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	orders, total, err := h.orderService.ListOrders(ctx, &params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"LIST_FAILED",
			"Failed to list orders",
			err.Error(),
		))
		return
	}

	// Convert to response format
	var orderResponses []*models.OrderResponse
	for _, order := range orders {
		orderResponses = append(orderResponses, order.ToResponse())
	}

	// Calculate pagination
	pagination := models.CalculatePagination(params.Page, params.Limit, total)

	response := models.NewPaginatedResponse("Orders retrieved successfully", orderResponses, pagination)
	c.JSON(http.StatusOK, response)
}

// GetOrderByNumber handles getting an order by order number
func (h *Handlers) GetOrderByNumber(c *gin.Context) {
	orderNumber := c.Param("number")
	if orderNumber == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_ORDER_NUMBER",
			"Order number is required",
			nil,
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	order, err := h.orderService.GetOrderByNumber(ctx, orderNumber)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"ORDER_NOT_FOUND",
			"Order not found",
			err.Error(),
		))
		return
	}

	// Check if user can access this order
	userID, _ := h.getUserID(c)
	userRole, _ := c.Get("role")
	
	if userRole != "admin" && order.UserID != userID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			"FORBIDDEN",
			"You don't have permission to access this order",
			nil,
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Order retrieved successfully", order.ToResponse()))
}

// GetUserOrders handles getting orders for the authenticated user
func (h *Handlers) GetUserOrders(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"UNAUTHORIZED",
			"User not authenticated",
			err.Error(),
		))
		return
	}

	page, limit := h.getPaginationParams(c)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	orders, total, err := h.orderService.GetUserOrders(ctx, userID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"LIST_FAILED",
			"Failed to get user orders",
			err.Error(),
		))
		return
	}

	// Convert to response format
	var orderResponses []*models.OrderResponse
	for _, order := range orders {
		orderResponses = append(orderResponses, order.ToResponse())
	}

	// Calculate pagination
	pagination := models.CalculatePagination(page, limit, total)

	response := models.NewPaginatedResponse("User orders retrieved successfully", orderResponses, pagination)
	c.JSON(http.StatusOK, response)
}

// GetOrderStats handles getting order statistics (admin only)
func (h *Handlers) GetOrderStats(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stats, err := h.orderService.GetOrderStats(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"STATS_FAILED",
			"Failed to get order statistics",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Order statistics retrieved successfully", stats))
}
