package handlers

import (
	"context"
	"net/http"
	"time"

	"golang-gin-api/internal/models"
	"golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
)

// CreateProduct handles product creation
func (h *Handlers) CreateProduct(c *gin.Context) {
	var req models.ProductCreateRequest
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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	product, err := h.productService.CreateProduct(ctx, &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"PRODUCT_CREATION_FAILED",
			"Failed to create product",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("Product created successfully", product.ToResponse()))
}

// GetProduct handles getting a product by ID
func (h *Handlers) GetProduct(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid product ID",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	product, err := h.productService.GetProductByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"PRODUCT_NOT_FOUND",
			"Product not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Product retrieved successfully", product.ToResponse()))
}

// UpdateProduct handles updating a product
func (h *Handlers) UpdateProduct(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid product ID",
			err.Error(),
		))
		return
	}

	var req models.ProductUpdateRequest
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

	product, err := h.productService.UpdateProduct(ctx, id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"UPDATE_FAILED",
			"Failed to update product",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Product updated successfully", product.ToResponse()))
}

// DeleteProduct handles deleting a product
func (h *Handlers) DeleteProduct(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid product ID",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = h.productService.DeleteProduct(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"DELETE_FAILED",
			"Failed to delete product",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Product deleted successfully", nil))
}

// ListProducts handles listing products with filtering and pagination
func (h *Handlers) ListProducts(c *gin.Context) {
	var params models.ProductQueryParams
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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	products, total, err := h.productService.ListProducts(ctx, &params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"LIST_FAILED",
			"Failed to list products",
			err.Error(),
		))
		return
	}

	// Convert to response format
	var productResponses []*models.ProductResponse
	for _, product := range products {
		productResponses = append(productResponses, product.ToResponse())
	}

	// Calculate pagination
	pagination := models.CalculatePagination(params.Page, params.Limit, total)

	response := models.NewPaginatedResponse("Products retrieved successfully", productResponses, pagination)
	c.JSON(http.StatusOK, response)
}

// SearchProducts handles product search
func (h *Handlers) SearchProducts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_QUERY",
			"Search query is required",
			nil,
		))
		return
	}

	page, limit := h.getPaginationParams(c)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	products, total, err := h.productService.SearchProducts(ctx, query, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"SEARCH_FAILED",
			"Failed to search products",
			err.Error(),
		))
		return
	}

	// Convert to response format
	var productResponses []*models.ProductResponse
	for _, product := range products {
		productResponses = append(productResponses, product.ToResponse())
	}

	// Calculate pagination
	pagination := models.CalculatePagination(page, limit, total)

	response := models.NewPaginatedResponse("Products search completed", productResponses, pagination)
	c.JSON(http.StatusOK, response)
}

// GetProductBySKU handles getting a product by SKU
func (h *Handlers) GetProductBySKU(c *gin.Context) {
	sku := c.Param("sku")
	if sku == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_SKU",
			"SKU is required",
			nil,
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	product, err := h.productService.GetProductBySKU(ctx, sku)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"PRODUCT_NOT_FOUND",
			"Product not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Product retrieved successfully", product.ToResponse()))
}

// GetProductsByCategory handles getting products by category
func (h *Handlers) GetProductsByCategory(c *gin.Context) {
	category := c.Param("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_CATEGORY",
			"Category is required",
			nil,
		))
		return
	}

	page, limit := h.getPaginationParams(c)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	products, total, err := h.productService.GetProductsByCategory(ctx, category, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"LIST_FAILED",
			"Failed to get products by category",
			err.Error(),
		))
		return
	}

	// Convert to response format
	var productResponses []*models.ProductResponse
	for _, product := range products {
		productResponses = append(productResponses, product.ToResponse())
	}

	// Calculate pagination
	pagination := models.CalculatePagination(page, limit, total)

	response := models.NewPaginatedResponse("Products retrieved successfully", productResponses, pagination)
	c.JSON(http.StatusOK, response)
}

// GetProductsByBrand handles getting products by brand
func (h *Handlers) GetProductsByBrand(c *gin.Context) {
	brand := c.Param("brand")
	if brand == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_BRAND",
			"Brand is required",
			nil,
		))
		return
	}

	page, limit := h.getPaginationParams(c)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	products, total, err := h.productService.GetProductsByBrand(ctx, brand, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"LIST_FAILED",
			"Failed to get products by brand",
			err.Error(),
		))
		return
	}

	// Convert to response format
	var productResponses []*models.ProductResponse
	for _, product := range products {
		productResponses = append(productResponses, product.ToResponse())
	}

	// Calculate pagination
	pagination := models.CalculatePagination(page, limit, total)

	response := models.NewPaginatedResponse("Products retrieved successfully", productResponses, pagination)
	c.JSON(http.StatusOK, response)
}

// GetCategories handles getting all product categories
func (h *Handlers) GetCategories(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	categories, err := h.productService.GetCategories(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"LIST_FAILED",
			"Failed to get categories",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Categories retrieved successfully", categories))
}

// GetBrands handles getting all product brands
func (h *Handlers) GetBrands(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	brands, err := h.productService.GetBrands(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"LIST_FAILED",
			"Failed to get brands",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Brands retrieved successfully", brands))
}

// UpdateStock handles updating product stock
func (h *Handlers) UpdateStock(c *gin.Context) {
	idParam := c.Param("id")
	id, err := utils.ParseObjectID(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_ID",
			"Invalid product ID",
			err.Error(),
		))
		return
	}

	var req struct {
		Quantity int `json:"quantity" binding:"required"`
	}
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

	err = h.productService.UpdateStock(ctx, id, req.Quantity)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"STOCK_UPDATE_FAILED",
			"Failed to update stock",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Stock updated successfully", nil))
}
