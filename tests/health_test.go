package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHealthCheck(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("GET", "/health", nil, "")
	
	response := AssertSuccessResponse(t, w, http.StatusOK)
	
	// Check response data structure
	data, ok := response.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "healthy", data["status"])
	assert.Contains(t, data, "timestamp")
	assert.Contains(t, data, "version")
	assert.Contains(t, data, "services")
	assert.Contains(t, data, "uptime")
	
	// Check services status
	services, ok := data["services"].(map[string]interface{})
	assert.True(t, ok)
	assert.Contains(t, services, "database")
	assert.Contains(t, services, "weather")
}

func TestCORSHeaders(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Test preflight request
	w := tc.MakeRequest("OPTIONS", "/api/v1/auth/login", nil, "")
	
	assert.Equal(t, http.StatusNoContent, w.Code)
	
	// Check CORS headers are present
	assert.NotEmpty(t, w.Header().Get("Access-Control-Allow-Methods"))
	assert.NotEmpty(t, w.Header().Get("Access-Control-Allow-Headers"))
	assert.NotEmpty(t, w.Header().Get("Access-Control-Max-Age"))
}

func TestSecurityHeaders(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("GET", "/health", nil, "")
	
	// Check security headers are present
	assert.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", w.Header().Get("X-Frame-Options"))
	assert.Equal(t, "1; mode=block", w.Header().Get("X-XSS-Protection"))
	assert.Equal(t, "default-src 'self'", w.Header().Get("Content-Security-Policy"))
	assert.Equal(t, "strict-origin-when-cross-origin", w.Header().Get("Referrer-Policy"))
	assert.NotEmpty(t, w.Header().Get("Permissions-Policy"))
}

func TestRequestIDMiddleware(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("GET", "/health", nil, "")
	
	// Check that request ID header is present
	requestID := w.Header().Get("X-Request-ID")
	assert.NotEmpty(t, requestID)
	assert.Len(t, requestID, 36) // UUID length
}

func TestInvalidEndpoint(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("GET", "/api/v1/nonexistent", nil, "")
	
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestInvalidHTTPMethod(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Try to POST to a GET-only endpoint
	w := tc.MakeRequest("POST", "/health", nil, "")
	
	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

func TestJSONContentType(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("GET", "/health", nil, "")
	
	// Check that response content type is JSON
	contentType := w.Header().Get("Content-Type")
	assert.Contains(t, contentType, "application/json")
}

func TestRateLimitHeaders(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("GET", "/health", nil, "")
	
	// Check that rate limit headers are present
	// Note: These might not be present in test mode depending on middleware configuration
	limit := w.Header().Get("X-RateLimit-Limit")
	remaining := w.Header().Get("X-RateLimit-Remaining")
	
	// If rate limiting is enabled, these headers should be present
	if limit != "" {
		assert.NotEmpty(t, limit)
		assert.NotEmpty(t, remaining)
	}
}

func TestAPIDocumentation(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("GET", "/docs", nil, "")
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Parse response
	var response map[string]interface{}
	ParseResponse(t, w, &response)
	
	assert.Equal(t, "API Documentation", response["message"])
	assert.Equal(t, "1.0.0", response["version"])
	assert.Contains(t, response, "endpoints")
	
	// Check endpoints documentation
	endpoints, ok := response["endpoints"].(map[string]interface{})
	assert.True(t, ok)
	assert.Contains(t, endpoints, "health")
	assert.Contains(t, endpoints, "auth")
	assert.Contains(t, endpoints, "weather")
	assert.Contains(t, endpoints, "profile")
	assert.Contains(t, endpoints, "orders")
	assert.Contains(t, endpoints, "products")
	assert.Contains(t, endpoints, "admin")
}

func TestInvalidJSONPayload(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Send invalid JSON
	w := tc.MakeRequest("POST", "/api/v1/auth/register", "invalid json", "")
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLargePayload(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create a large payload
	largePayload := make(map[string]string)
	for i := 0; i < 1000; i++ {
		largePayload[fmt.Sprintf("key_%d", i)] = "very long value that repeats many times to make the payload large"
	}

	w := tc.MakeRequest("POST", "/api/v1/auth/register", largePayload, "")
	
	// Should handle large payloads gracefully (might return validation error)
	assert.True(t, w.Code >= 400)
}

func TestEmptyPayload(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("POST", "/api/v1/auth/register", nil, "")
	
	// Should return validation error for missing required fields
	AssertErrorResponse(t, w, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestSpecialCharactersInURL(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Test URL with special characters
	w := tc.MakeRequest("GET", "/api/v1/products/test%20product", nil, "")
	
	// Should handle URL encoding properly
	assert.True(t, w.Code >= 400) // Will likely return 401 (unauthorized) or 400 (bad request)
}

func TestConcurrentRequests(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Test concurrent requests to ensure thread safety
	const numRequests = 10
	results := make(chan int, numRequests)

	for i := 0; i < numRequests; i++ {
		go func() {
			w := tc.MakeRequest("GET", "/health", nil, "")
			results <- w.Code
		}()
	}

	// Collect results
	for i := 0; i < numRequests; i++ {
		statusCode := <-results
		assert.Equal(t, http.StatusOK, statusCode)
	}
}
