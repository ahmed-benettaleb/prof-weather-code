package tests

import (
	"fmt"
	"net/http"
	"testing"

	"golang-gin-api/internal/models"

	"github.com/stretchr/testify/assert"
)

func TestCreateOrder(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create admin user and product
	admin, _ := tc.CreateTestUser(t, "admin")
	product := tc.CreateTestProduct(t, admin.ID)

	// Create regular user
	_, userToken := tc.CreateTestUser(t, "user")

	tests := []struct {
		name           string
		request        models.OrderCreateRequest
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Valid order creation",
			request: models.OrderCreateRequest{
				Items: []models.OrderItemRequest{
					{
						ProductID: product.ID,
						Quantity:  2,
					},
				},
				ShippingAddress: models.ShippingAddress{
					FirstName: "John",
					LastName:  "Doe",
					Address1:  "123 Main St",
					City:      "New York",
					State:     "NY",
					ZipCode:   "10001",
					Country:   "USA",
					Phone:     "555-1234",
				},
				PaymentMethod: "credit_card",
				Notes:         "Test order",
			},
			token:          userToken,
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Invalid product ID",
			request: models.OrderCreateRequest{
				Items: []models.OrderItemRequest{
					{
						ProductID: admin.ID, // Using user ID instead of product ID
						Quantity:  1,
					},
				},
				ShippingAddress: models.ShippingAddress{
					FirstName: "John",
					LastName:  "Doe",
					Address1:  "123 Main St",
					City:      "New York",
					State:     "NY",
					ZipCode:   "10001",
					Country:   "USA",
					Phone:     "555-1234",
				},
				PaymentMethod: "credit_card",
			},
			token:          userToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "ORDER_CREATION_FAILED",
		},
		{
			name: "Insufficient stock",
			request: models.OrderCreateRequest{
				Items: []models.OrderItemRequest{
					{
						ProductID: product.ID,
						Quantity:  1000, // More than available stock
					},
				},
				ShippingAddress: models.ShippingAddress{
					FirstName: "John",
					LastName:  "Doe",
					Address1:  "123 Main St",
					City:      "New York",
					State:     "NY",
					ZipCode:   "10001",
					Country:   "USA",
					Phone:     "555-1234",
				},
				PaymentMethod: "credit_card",
			},
			token:          userToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "ORDER_CREATION_FAILED",
		},
		{
			name: "Missing shipping address",
			request: models.OrderCreateRequest{
				Items: []models.OrderItemRequest{
					{
						ProductID: product.ID,
						Quantity:  1,
					},
				},
				PaymentMethod: "credit_card",
			},
			token:          userToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "No token",
			request: models.OrderCreateRequest{
				Items: []models.OrderItemRequest{
					{
						ProductID: product.ID,
						Quantity:  1,
					},
				},
				ShippingAddress: models.ShippingAddress{
					FirstName: "John",
					LastName:  "Doe",
					Address1:  "123 Main St",
					City:      "New York",
					State:     "NY",
					ZipCode:   "10001",
					Country:   "USA",
					Phone:     "555-1234",
				},
				PaymentMethod: "credit_card",
			},
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "UNAUTHORIZED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tc.MakeRequest("POST", "/api/v1/orders", tt.request, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "order_number")
				assert.Contains(t, data, "status")
				assert.Contains(t, data, "total")
				assert.Equal(t, "pending", data["status"])
			}
		})
	}
}

func TestGetOrder(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create users and product
	admin, _ := tc.CreateTestUser(t, "admin")
	product := tc.CreateTestProduct(t, admin.ID)
	user, userToken := tc.CreateTestUser(t, "user")
	otherUser, otherUserToken := tc.CreateTestUser(t, "user")

	// Create order for user
	orderReq := models.OrderCreateRequest{
		Items: []models.OrderItemRequest{
			{
				ProductID: product.ID,
				Quantity:  1,
			},
		},
		ShippingAddress: models.ShippingAddress{
			FirstName: "John",
			LastName:  "Doe",
			Address1:  "123 Main St",
			City:      "New York",
			State:     "NY",
			ZipCode:   "10001",
			Country:   "USA",
			Phone:     "555-1234",
		},
		PaymentMethod: "credit_card",
	}

	ctx := tc.Config.Database
	order, err := tc.OrderService.CreateOrder(ctx, &orderReq, user.ID)
	assert.NoError(t, err)

	tests := []struct {
		name           string
		orderID        string
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid order retrieval by owner",
			orderID:        order.ID.Hex(),
			token:          userToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Access denied for other user",
			orderID:        order.ID.Hex(),
			token:          otherUserToken,
			expectedStatus: http.StatusForbidden,
			expectedError:  "FORBIDDEN",
		},
		{
			name:           "Invalid order ID",
			orderID:        "invalid-id",
			token:          userToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_ID",
		},
		{
			name:           "Non-existent order",
			orderID:        "507f1f77bcf86cd799439011", // Valid ObjectID but doesn't exist
			token:          userToken,
			expectedStatus: http.StatusNotFound,
			expectedError:  "ORDER_NOT_FOUND",
		},
		{
			name:           "No token",
			orderID:        order.ID.Hex(),
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "UNAUTHORIZED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := fmt.Sprintf("/api/v1/orders/%s", tt.orderID)
			w := tc.MakeRequest("GET", url, nil, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "order_number")
				assert.Contains(t, data, "status")
				assert.Contains(t, data, "total")
			}
		})
	}
}

func TestListUserOrders(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create users and product
	admin, _ := tc.CreateTestUser(t, "admin")
	product := tc.CreateTestProduct(t, admin.ID)
	user, userToken := tc.CreateTestUser(t, "user")

	// Create multiple orders for user
	orderReq := models.OrderCreateRequest{
		Items: []models.OrderItemRequest{
			{
				ProductID: product.ID,
				Quantity:  1,
			},
		},
		ShippingAddress: models.ShippingAddress{
			FirstName: "John",
			LastName:  "Doe",
			Address1:  "123 Main St",
			City:      "New York",
			State:     "NY",
			ZipCode:   "10001",
			Country:   "USA",
			Phone:     "555-1234",
		},
		PaymentMethod: "credit_card",
	}

	ctx := tc.Config.Database
	for i := 0; i < 3; i++ {
		_, err := tc.OrderService.CreateOrder(ctx, &orderReq, user.ID)
		assert.NoError(t, err)
	}

	tests := []struct {
		name           string
		queryParams    string
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "List user orders",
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
			name:           "No token",
			queryParams:    "",
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "UNAUTHORIZED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/orders" + tt.queryParams
			w := tc.MakeRequest("GET", url, nil, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertPaginatedResponse(t, w, tt.expectedStatus)
				
				// Check pagination structure
				assert.NotNil(t, response.Pagination)
				assert.GreaterOrEqual(t, response.Pagination.Total, int64(3))
			}
		})
	}
}

func TestUpdateOrder(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create users and product
	admin, _ := tc.CreateTestUser(t, "admin")
	product := tc.CreateTestProduct(t, admin.ID)
	user, userToken := tc.CreateTestUser(t, "user")
	otherUser, otherUserToken := tc.CreateTestUser(t, "user")

	// Create order for user
	orderReq := models.OrderCreateRequest{
		Items: []models.OrderItemRequest{
			{
				ProductID: product.ID,
				Quantity:  1,
			},
		},
		ShippingAddress: models.ShippingAddress{
			FirstName: "John",
			LastName:  "Doe",
			Address1:  "123 Main St",
			City:      "New York",
			State:     "NY",
			ZipCode:   "10001",
			Country:   "USA",
			Phone:     "555-1234",
		},
		PaymentMethod: "credit_card",
	}

	ctx := tc.Config.Database
	order, err := tc.OrderService.CreateOrder(ctx, &orderReq, user.ID)
	assert.NoError(t, err)

	tests := []struct {
		name           string
		orderID        string
		request        models.OrderUpdateRequest
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name:    "Valid order update by owner",
			orderID: order.ID.Hex(),
			request: models.OrderUpdateRequest{
				Notes: "Updated notes",
			},
			token:          userToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:    "Access denied for other user",
			orderID: order.ID.Hex(),
			request: models.OrderUpdateRequest{
				Notes: "Unauthorized update",
			},
			token:          otherUserToken,
			expectedStatus: http.StatusForbidden,
			expectedError:  "FORBIDDEN",
		},
		{
			name:    "Invalid order ID",
			orderID: "invalid-id",
			request: models.OrderUpdateRequest{
				Notes: "Updated notes",
			},
			token:          userToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_ID",
		},
		{
			name:    "Invalid status",
			orderID: order.ID.Hex(),
			request: models.OrderUpdateRequest{
				Status: "invalid_status",
			},
			token:          userToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := fmt.Sprintf("/api/v1/orders/%s", tt.orderID)
			w := tc.MakeRequest("PUT", url, tt.request, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				
				if tt.request.Notes != "" {
					assert.Equal(t, tt.request.Notes, data["notes"])
				}
			}
		})
	}
}

func TestCancelOrder(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create users and product
	admin, _ := tc.CreateTestUser(t, "admin")
	product := tc.CreateTestProduct(t, admin.ID)
	user, userToken := tc.CreateTestUser(t, "user")
	otherUser, otherUserToken := tc.CreateTestUser(t, "user")

	// Create order for user
	orderReq := models.OrderCreateRequest{
		Items: []models.OrderItemRequest{
			{
				ProductID: product.ID,
				Quantity:  1,
			},
		},
		ShippingAddress: models.ShippingAddress{
			FirstName: "John",
			LastName:  "Doe",
			Address1:  "123 Main St",
			City:      "New York",
			State:     "NY",
			ZipCode:   "10001",
			Country:   "USA",
			Phone:     "555-1234",
		},
		PaymentMethod: "credit_card",
	}

	ctx := tc.Config.Database
	order, err := tc.OrderService.CreateOrder(ctx, &orderReq, user.ID)
	assert.NoError(t, err)

	tests := []struct {
		name           string
		orderID        string
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Access denied for other user",
			orderID:        order.ID.Hex(),
			token:          otherUserToken,
			expectedStatus: http.StatusForbidden,
			expectedError:  "FORBIDDEN",
		},
		{
			name:           "Invalid order ID",
			orderID:        "invalid-id",
			token:          userToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_ID",
		},
		{
			name:           "Valid order cancellation by owner",
			orderID:        order.ID.Hex(),
			token:          userToken,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Already cancelled order",
			orderID:        order.ID.Hex(),
			token:          userToken,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "CANCEL_FAILED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := fmt.Sprintf("/api/v1/orders/%s", tt.orderID)
			w := tc.MakeRequest("DELETE", url, nil, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				AssertSuccessResponse(t, w, tt.expectedStatus)
			}
		})
	}
}
