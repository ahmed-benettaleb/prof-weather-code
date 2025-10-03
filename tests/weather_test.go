package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetCurrentWeather(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid city request",
			queryParams:    "?city=London&country=GB&units=metric",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
		{
			name:           "Valid coordinates request",
			queryParams:    "?lat=51.5074&lon=-0.1278&units=metric",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
		{
			name:           "Missing location parameters",
			queryParams:    "?units=metric",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name:           "Invalid latitude",
			queryParams:    "?lat=invalid&lon=-0.1278",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name:           "Invalid longitude",
			queryParams:    "?lat=51.5074&lon=invalid",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name:           "Latitude out of range",
			queryParams:    "?lat=91&lon=-0.1278",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name:           "Longitude out of range",
			queryParams:    "?lat=51.5074&lon=181",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name:           "Invalid units",
			queryParams:    "?city=London&units=invalid",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/weather/current" + tt.queryParams
			w := tc.MakeRequest("GET", url, nil, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "location")
				assert.Contains(t, data, "current")
				assert.Contains(t, data, "timestamp")
				assert.Contains(t, data, "source")
			}
		})
	}
}

func TestGetWeatherByCity(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid city request",
			queryParams:    "?city=London&country=GB",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
		{
			name:           "Missing city parameter",
			queryParams:    "?country=GB",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "MISSING_CITY",
		},
		{
			name:           "City with units",
			queryParams:    "?city=Paris&units=imperial",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
		{
			name:           "City with language",
			queryParams:    "?city=Tokyo&lang=ja",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/weather/current/city" + tt.queryParams
			w := tc.MakeRequest("GET", url, nil, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "location")
				assert.Contains(t, data, "current")
			}
		})
	}
}

func TestGetWeatherByCoordinates(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid coordinates request",
			queryParams:    "?lat=40.7128&lon=-74.0060",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
		{
			name:           "Missing latitude",
			queryParams:    "?lon=-74.0060",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "MISSING_COORDINATES",
		},
		{
			name:           "Missing longitude",
			queryParams:    "?lat=40.7128",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "MISSING_COORDINATES",
		},
		{
			name:           "Invalid latitude format",
			queryParams:    "?lat=invalid&lon=-74.0060",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_LATITUDE",
		},
		{
			name:           "Invalid longitude format",
			queryParams:    "?lat=40.7128&lon=invalid",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_LONGITUDE",
		},
		{
			name:           "Latitude out of range (too high)",
			queryParams:    "?lat=91&lon=-74.0060",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_LATITUDE_RANGE",
		},
		{
			name:           "Latitude out of range (too low)",
			queryParams:    "?lat=-91&lon=-74.0060",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_LATITUDE_RANGE",
		},
		{
			name:           "Longitude out of range (too high)",
			queryParams:    "?lat=40.7128&lon=181",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_LONGITUDE_RANGE",
		},
		{
			name:           "Longitude out of range (too low)",
			queryParams:    "?lat=40.7128&lon=-181",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_LONGITUDE_RANGE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/weather/current/coordinates" + tt.queryParams
			w := tc.MakeRequest("GET", url, nil, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "location")
				assert.Contains(t, data, "current")
			}
		})
	}
}

func TestGetWeatherForecast(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid forecast request by city",
			queryParams:    "?city=London&country=GB&days=3",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
		{
			name:           "Valid forecast request by coordinates",
			queryParams:    "?lat=51.5074&lon=-0.1278&days=5",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
		{
			name:           "Missing location parameters",
			queryParams:    "?days=3",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name:           "Default days parameter",
			queryParams:    "?city=Paris",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/weather/forecast" + tt.queryParams
			w := tc.MakeRequest("GET", url, nil, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "location")
				assert.Contains(t, data, "forecast")
				assert.Contains(t, data, "timestamp")
				assert.Contains(t, data, "source")
			}
		})
	}
}

func TestGetWeatherForecastByCity(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid city forecast request",
			queryParams:    "?city=London&days=3",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
		{
			name:           "Missing city parameter",
			queryParams:    "?days=3",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "MISSING_CITY",
		},
		{
			name:           "Invalid days parameter (too low)",
			queryParams:    "?city=London&days=0",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_DAYS",
		},
		{
			name:           "Invalid days parameter (too high)",
			queryParams:    "?city=London&days=10",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_DAYS",
		},
		{
			name:           "Default days parameter",
			queryParams:    "?city=Paris",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/weather/forecast/city" + tt.queryParams
			w := tc.MakeRequest("GET", url, nil, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "location")
				assert.Contains(t, data, "forecast")
			}
		})
	}
}

func TestGetWeatherForecastByCoordinates(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid coordinates forecast request",
			queryParams:    "?lat=40.7128&lon=-74.0060&days=3",
			expectedStatus: http.StatusInternalServerError, // Will fail without real API key
			expectedError:  "WEATHER_API_ERROR",
		},
		{
			name:           "Missing coordinates",
			queryParams:    "?days=3",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "MISSING_COORDINATES",
		},
		{
			name:           "Invalid days parameter",
			queryParams:    "?lat=40.7128&lon=-74.0060&days=0",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "INVALID_DAYS",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/weather/forecast/coordinates" + tt.queryParams
			w := tc.MakeRequest("GET", url, nil, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "location")
				assert.Contains(t, data, "forecast")
			}
		})
	}
}

func TestSearchCities(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid city search",
			queryParams:    "?q=London",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Search with limit",
			queryParams:    "?q=New&limit=5",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Missing query parameter",
			queryParams:    "",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "MISSING_QUERY",
		},
		{
			name:           "Empty query parameter",
			queryParams:    "?q=",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "MISSING_QUERY",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/weather/cities/search" + tt.queryParams
			w := tc.MakeRequest("GET", url, nil, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure (array of cities)
				data, ok := response.Data.([]interface{})
				assert.True(t, ok)
				
				// If there are results, check structure
				if len(data) > 0 {
					city, ok := data[0].(map[string]interface{})
					assert.True(t, ok)
					assert.Contains(t, city, "name")
					assert.Contains(t, city, "country")
					assert.Contains(t, city, "lat")
					assert.Contains(t, city, "lon")
				}
			}
		})
	}
}

func TestGetWeatherMultiple(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	tests := []struct {
		name           string
		request        map[string]interface{}
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Valid multiple weather request",
			request: map[string]interface{}{
				"locations": []map[string]interface{}{
					{"city": "London", "country": "GB"},
					{"lat": 40.7128, "lon": -74.0060},
				},
				"units": "metric",
			},
			expectedStatus: http.StatusOK, // Will return partial results even with API errors
		},
		{
			name: "Empty locations array",
			request: map[string]interface{}{
				"locations": []map[string]interface{}{},
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "Missing locations field",
			request: map[string]interface{}{
				"units": "metric",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
		{
			name: "Too many locations",
			request: map[string]interface{}{
				"locations": make([]map[string]interface{}, 15), // More than max allowed
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "VALIDATION_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tc.MakeRequest("POST", "/api/v1/weather/multiple", tt.request, "")

			if tt.expectedError != "" {
				AssertErrorResponse(t, w, tt.expectedStatus, tt.expectedError)
			} else {
				response := AssertSuccessResponse(t, w, tt.expectedStatus)
				
				// Check response data structure
				data, ok := response.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "results")
				assert.Contains(t, data, "count")
			}
		})
	}
}

func TestGetWeatherHistory(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("GET", "/api/v1/weather/history?city=London", nil, "")
	AssertErrorResponse(t, w, http.StatusNotImplemented, "NOT_IMPLEMENTED")
}

func TestGetWeatherAlerts(t *testing.T) {
	tc := SetupTestEnvironment(t)
	defer tc.CleanupTestEnvironment(t)

	w := tc.MakeRequest("GET", "/api/v1/weather/alerts?city=London", nil, "")
	AssertErrorResponse(t, w, http.StatusNotImplemented, "NOT_IMPLEMENTED")
}
