package tests

import (
	"fmt"
	"net/http"
	"testing"

	"golang-gin-api/internal/models"

	"github.com/stretchr/testify/assert"
)

func TestCreateProduct(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create admin user
	_, adminToken := tc.CreateTestUser(t, "admin")

	tests := []struct {
		name           string
		request        models.ProductCreateRequest
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Valid product creation",
			request: models.ProductCreateRequest{
				Name:        "Test Product",
				Description: "Test product description",
				Price:       99.99,
				Category:    "Electronics",
				Brand:       "TestBrand",
				SKU:         "TEST-001",
				Stock:       100,
				Tags:        []string{"test", "electronics"},
				Images:      []string{"image1.jpg"},
			},
			token:          adminToken,
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Missing required fields",
			request: models.ProductCreateRequest{
				Name:  "Test Product",
				Price: 99.99,
				// Missing other required fields
			},
			token:          adminToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "Invalid price",
			request: models.ProductCreateRequest{
				Name:        "Test Product",
				Description: "Test product description",
				Price:       -10.0, // Invalid negative price
				Category:    "Electronics",
				Brand:       "TestBrand",
				SKU:         "TEST-002",
				Stock:       100,
			},
			token:          adminToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "No admin token",
			request: models.ProductCreateRequest{
				Name:        "Test Product",
				Description: "Test product description",
				Price:       99.99,
				Category:    "Electronics",
				Brand:       "TestBrand",
				SKU:         "TEST-003",
				Stock:       100,
			},
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "UNAUTHORIZED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tc.MakeRequest("POST", "/api/v1/admin/products", tt.request, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Equal(t, tt.request.Name, data["name"])
				assert.Equal(t, tt.request.Price, data["price"])
				assert.Equal(t, tt.request.SKU, data["sku"])
			}
		})
	}
}

func TestGetProduct(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create admin user and product
	admin, adminToken := tc.CreateTestUser(t, "admin")
	product := tc.CreateTestProduct(t, admin.ID)

	// Create regular user
	_, userToken := tc.CreateTestUser(t, "user")

	tests := []struct {
		name           string
		productID      string
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid product retrieval",
			productID:      product.ID.Hex(),
			token:          userToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid product ID",
			productID:      "invalid-id",
			token:          userToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_ID",
		},
		{
			name:           "Non-existent product",
			productID:      "507f1f77bcf86cd799439011", // Valid ObjectID but doesn't exist
			token:          userToken,
			expectedStatus: http.StatusNotFound,
			expectedError:  "PRODUCT_NOT_FOUND",
		},
		{
			name:           "No token",
			productID:      product.ID.Hex(),
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "UNAUTHORIZED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := fmt.Sprintf("/api/v1/products/%s", tt.productID)
			w := tc.MakeRequest("GET", url, nil, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Equal(t, product.Name, data["name"])
				assert.Equal(t, product.SKU, data["sku"])
			}
		})
	}
}

func TestListProducts(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create admin user and products
	admin, _ := tc.CreateTestUser(t, "admin")
	for i := 0; i < 5; i++ {
		tc.CreateTestProduct(t, admin.ID)
	}

	// Create regular user
	_, userToken := tc.CreateTestUser(t, "user")

	tests := []struct {
		name           string
		queryParams    string
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "List all products",
			queryParams:    "",
			token:          userToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "List with pagination",
			queryParams:    "?page=1&limit=2",
			token:          userToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "List with category filter",
			queryParams:    "?category=Electronics",
			token:          userToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "List with search",
			queryParams:    "?search=Test",
			token:          userToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "No token",
			queryParams:    "",
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "UNAUTHORIZED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/products" + tt.queryParams
			w := tc.MakeRequest("GET", url, nil, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertPaginatedResponse(t, w, tt.expectedStatus)
				
				// Check pagination structure
				assert.NotNil(t, response.Pagination)
				assert.GreaterOrEqual(t, response.Pagination.Total, int64(0))
			}
		})
	}
}

func TestUpdateProduct(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create admin user and product
	admin, adminToken := tc.CreateTestUser(t, "admin")
	product := tc.CreateTestProduct(t, admin.ID)

	// Create regular user
	_, userToken := tc.CreateTestUser(t, "user")

	tests := []struct {
		name           string
		productID      string
		request        models.ProductUpdateRequest
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name:      "Valid product update",
			productID: product.ID.Hex(),
			request: models.ProductUpdateRequest{
				Name:        "Updated Product Name",
				Description: "Updated description",
			},
			token:          adminToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:      "Invalid price update",
			productID: product.ID.Hex(),
			request: models.ProductUpdateRequest{
				Price: func() *float64 { p := -10.0; return &p }(), // Invalid negative price
			},
			token:          adminToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name:      "Non-admin user",
			productID: product.ID.Hex(),
			request: models.ProductUpdateRequest{
				Name: "Updated Name",
			},
			token:          userToken,
			expectedStatus: http.StatusForbidden,
			expectedError:  "FORBIDDEN",
		},
		{
			name:      "Invalid product ID",
			productID: "invalid-id",
			request: models.ProductUpdateRequest{
				Name: "Updated Name",
			},
			token:          adminToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := fmt.Sprintf("/api/v1/admin/products/%s", tt.productID)
			w := tc.MakeRequest("PUT", url, tt.request, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				
				if tt.request.Name != "" {
					assert.Equal(t, tt.request.Name, data["name"])
				}
				if tt.request.Description != "" {
					assert.Equal(t, tt.request.Description, data["description"])
				}
			}
		})
	}
}

func TestDeleteProduct(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create admin user and product
	admin, adminToken := tc.CreateTestUser(t, "admin")
	product := tc.CreateTestProduct(t, admin.ID)

	// Create regular user
	_, userToken := tc.CreateTestUser(t, "user")

	tests := []struct {
		name           string
		productID      string
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Non-admin user",
			productID:      product.ID.Hex(),
			token:          userToken,
			expectedStatus: http.StatusForbidden,
			expectedError:  "FORBIDDEN",
		},
		{
			name:           "Invalid product ID",
			productID:      "invalid-id",
			token:          adminToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_ID",
		},
		{
			name:           "Valid product deletion",
			productID:      product.ID.Hex(),
			token:          adminToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Already deleted product",
			productID:      product.ID.Hex(),
			token:          adminToken,
			expectedStatus: http.StatusNotFound,
			expectedError:  "DELETE_FAILED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := fmt.Sprintf("/api/v1/admin/products/%s", tt.productID)
			w := tc.MakeRequest("DELETE", url, nil, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				AssertSuccessResponse(t, w, tt.expectedStatus)
			}
		})
	}
}
