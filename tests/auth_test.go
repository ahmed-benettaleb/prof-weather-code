package tests

import (
	"net/http"
	"testing"

	"golang-gin-api/internal/models"

	"github.com/stretchr/testify/assert"
)

func TestRegister(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	tests := []struct {
		name           string
		request        models.UserCreateRequest
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Valid registration",
			request: models.UserCreateRequest{
				Username:  "testuser",
				Email:     "test@example.com",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
				Role:      "user",
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Invalid email",
			request: models.UserCreateRequest{
				Username:  "testuser2",
				Email:     "invalid-email",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
				Role:      "user",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "Short password",
			request: models.UserCreateRequest{
				Username:  "testuser3",
				Email:     "test3@example.com",
				Password:  "123",
				FirstName: "Test",
				LastName:  "User",
				Role:      "user",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "Missing required fields",
			request: models.UserCreateRequest{
				Username: "testuser4",
				Email:    "test4@example.com",
				Password: "password123",
				// Missing FirstName, LastName, Role
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tc.MakeRequest("POST", "/api/v1/auth/register", tt.request, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "user")
				assert.Contains(t, data, "access_token")
				assert.Contains(t, data, "refresh_token")
				assert.Contains(t, data, "expires_in")
			}
		})
	}
}

func TestLogin(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create a test user first
	user, _ := tc.CreateTestUser(t, "user")

	tests := []struct {
		name           string
		request        models.LoginRequest
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Valid login",
			request: models.LoginRequest{
				Email:    user.Email,
				Password: "password123",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Invalid email",
			request: models.LoginRequest{
				Email:    "nonexistent@example.com",
				Password: "password123",
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "LOGIN_FAILED",
		},
		{
			name: "Invalid password",
			request: models.LoginRequest{
				Email:    user.Email,
				Password: "wrongpassword",
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "LOGIN_FAILED",
		},
		{
			name: "Missing email",
			request: models.LoginRequest{
				Password: "password123",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "Missing password",
			request: models.LoginRequest{
				Email: user.Email,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tc.MakeRequest("POST", "/api/v1/auth/login", tt.request, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "user")
				assert.Contains(t, data, "access_token")
				assert.Contains(t, data, "refresh_token")
				assert.Contains(t, data, "expires_in")
			}
		})
	}
}

func TestRefreshToken(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create a test user and get tokens
	user, _ := tc.CreateTestUser(t, "user")
	refreshToken, err := tc.JWTManager.GenerateRefreshToken(user.ID, user.Username, user.Email, user.Role)
	assert.NoError(t, err)

	tests := []struct {
		name           string
		request        models.RefreshTokenRequest
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Valid refresh token",
			request: models.RefreshTokenRequest{
				RefreshToken: refreshToken,
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Invalid refresh token",
			request: models.RefreshTokenRequest{
				RefreshToken: "invalid-token",
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "TOKEN_REFRESH_FAILED",
		},
		{
			name: "Missing refresh token",
			request: models.RefreshTokenRequest{},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tc.MakeRequest("POST", "/api/v1/auth/refresh", tt.request, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "user")
				assert.Contains(t, data, "access_token")
				assert.Contains(t, data, "refresh_token")
				assert.Contains(t, data, "expires_in")
			}
		})
	}
}

func TestGetProfile(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create a test user
	user, token := tc.CreateTestUser(t, "user")

	tests := []struct {
		name           string
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid token",
			token:          token,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "No token",
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "UNAUTHORIZED",
		},
		{
			name:           "Invalid token",
			token:          "invalid-token",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "INVALID_TOKEN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tc.MakeRequest("GET", "/api/v1/profile", nil, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Equal(t, user.Username, data["username"])
				assert.Equal(t, user.Email, data["email"])
				assert.Equal(t, user.Role, data["role"])
			}
		})
	}
}

func TestUpdateProfile(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create a test user
	_, token := tc.CreateTestUser(t, "user")

	tests := []struct {
		name           string
		request        models.UserUpdateRequest
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Valid update",
			request: models.UserUpdateRequest{
				FirstName: "Updated",
				LastName:  "Name",
			},
			token:          token,
			expectedStatus: http.StatusOK,
		},
		{
			name: "Invalid email format",
			request: models.UserUpdateRequest{
				Email: "invalid-email",
			},
			token:          token,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "No token",
			request: models.UserUpdateRequest{
				FirstName: "Updated",
			},
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "UNAUTHORIZED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tc.MakeRequest("PUT", "/api/v1/profile", tt.request, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				
				if tt.request.FirstName != "" {
					assert.Equal(t, tt.request.FirstName, data["first_name"])
				}
				if tt.request.LastName != "" {
					assert.Equal(t, tt.request.LastName, data["last_name"])
				}
			}
		})
	}
}

func TestChangePassword(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	// Create a test user
	_, token := tc.CreateTestUser(t, "user")

	tests := []struct {
		name           string
		request        models.ChangePasswordRequest
		token          string
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Valid password change",
			request: models.ChangePasswordRequest{
				CurrentPassword: "password123",
				NewPassword:     "newpassword123",
			},
			token:          token,
			expectedStatus: http.StatusOK,
		},
		{
			name: "Wrong current password",
			request: models.ChangePasswordRequest{
				CurrentPassword: "wrongpassword",
				NewPassword:     "newpassword123",
			},
			token:          token,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "PASSWORD_CHANGE_FAILED",
		},
		{
			name: "Short new password",
			request: models.ChangePasswordRequest{
				CurrentPassword: "password123",
				NewPassword:     "123",
			},
			token:          token,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "No token",
			request: models.ChangePasswordRequest{
				CurrentPassword: "password123",
				NewPassword:     "newpassword123",
			},
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "UNAUTHORIZED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tc.MakeRequest("POST", "/api/v1/profile/change-password", tt.request, tt.token)

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				AssertSuccessResponse(t, w, tt.expectedStatus)
			}
		})
	}
}
