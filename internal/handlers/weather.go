package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"golang-gin-api/internal/models"
	"golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
)

// GetWeatherByCity handles weather requests by city name
func (h *Handlers) GetWeatherByCity(c *gin.Context) {
	city := c.Query("city")
	if city == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_CITY",
			"City parameter is required",
			nil,
		))
		return
	}

	country := c.Query("country")
	units := c.DefaultQuery("units", "metric")
	lang := c.Query("lang")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	weather, err := h.weatherService.GetWeatherByCity(ctx, city, country, units, lang)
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

// GetWeatherByCoordinates handles weather requests by coordinates
func (h *Handlers) GetWeatherByCoordinates(c *gin.Context) {
	latStr := c.Query("lat")
	lonStr := c.Query("lon")

	if latStr == "" || lonStr == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_COORDINATES",
			"Both lat and lon parameters are required",
			nil,
		))
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_LATITUDE",
			"Invalid latitude value",
			err.Error(),
		))
		return
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_LONGITUDE",
			"Invalid longitude value",
			err.Error(),
		))
		return
	}

	// Validate coordinate ranges
	if lat < -90 || lat > 90 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_LATITUDE_RANGE",
			"Latitude must be between -90 and 90",
			nil,
		))
		return
	}

	if lon < -180 || lon > 180 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_LONGITUDE_RANGE",
			"Longitude must be between -180 and 180",
			nil,
		))
		return
	}

	units := c.DefaultQuery("units", "metric")
	lang := c.Query("lang")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	weather, err := h.weatherService.GetWeatherByCoordinates(ctx, lat, lon, units, lang)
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

// GetWeatherForecastByCity handles forecast requests by city name
func (h *Handlers) GetWeatherForecastByCity(c *gin.Context) {
	city := c.Query("city")
	if city == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_CITY",
			"City parameter is required",
			nil,
		))
		return
	}

	country := c.Query("country")
	units := c.DefaultQuery("units", "metric")
	lang := c.Query("lang")
	days := utils.ParseInt(c.DefaultQuery("days", "5"), 5)

	// Validate days parameter
	if days < 1 || days > 5 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_DAYS",
			"Days parameter must be between 1 and 5",
			nil,
		))
		return
	}

	req := &models.ForecastRequest{
		City:    city,
		Country: country,
		Units:   units,
		Lang:    lang,
		Days:    days,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	forecast, err := h.weatherService.GetWeatherForecast(ctx, req)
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

// GetWeatherForecastByCoordinates handles forecast requests by coordinates
func (h *Handlers) GetWeatherForecastByCoordinates(c *gin.Context) {
	latStr := c.Query("lat")
	lonStr := c.Query("lon")

	if latStr == "" || lonStr == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_COORDINATES",
			"Both lat and lon parameters are required",
			nil,
		))
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_LATITUDE",
			"Invalid latitude value",
			err.Error(),
		))
		return
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_LONGITUDE",
			"Invalid longitude value",
			err.Error(),
		))
		return
	}

	// Validate coordinate ranges
	if lat < -90 || lat > 90 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_LATITUDE_RANGE",
			"Latitude must be between -90 and 90",
			nil,
		))
		return
	}

	if lon < -180 || lon > 180 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_LONGITUDE_RANGE",
			"Longitude must be between -180 and 180",
			nil,
		))
		return
	}

	units := c.DefaultQuery("units", "metric")
	lang := c.Query("lang")
	days := utils.ParseInt(c.DefaultQuery("days", "5"), 5)

	// Validate days parameter
	if days < 1 || days > 5 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_DAYS",
			"Days parameter must be between 1 and 5",
			nil,
		))
		return
	}

	req := &models.ForecastRequest{
		Lat:   lat,
		Lon:   lon,
		Units: units,
		Lang:  lang,
		Days:  days,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	forecast, err := h.weatherService.GetWeatherForecast(ctx, req)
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

// SearchCities handles city search requests
func (h *Handlers) SearchCities(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_QUERY",
			"Search query parameter 'q' is required",
			nil,
		))
		return
	}

	limit := utils.ParseInt(c.DefaultQuery("limit", "10"), 10)
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cities, err := h.weatherService.SearchCities(ctx, query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"SEARCH_FAILED",
			"Failed to search cities",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Cities search completed", cities))
}

// GetWeatherMultiple handles multiple weather requests in a single call
func (h *Handlers) GetWeatherMultiple(c *gin.Context) {
	var req struct {
		Locations []struct {
			City    string  `json:"city,omitempty"`
			Country string  `json:"country,omitempty"`
			Lat     float64 `json:"lat,omitempty"`
			Lon     float64 `json:"lon,omitempty"`
		} `json:"locations" binding:"required,min=1,max=10"`
		Units string `json:"units,omitempty"`
		Lang  string `json:"lang,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var results []interface{}
	var errors []string

	for i, location := range req.Locations {
		var weather *models.WeatherResponse
		var err error

		if location.City != "" {
			weather, err = h.weatherService.GetWeatherByCity(ctx, location.City, location.Country, req.Units, req.Lang)
		} else if location.Lat != 0 && location.Lon != 0 {
			weather, err = h.weatherService.GetWeatherByCoordinates(ctx, location.Lat, location.Lon, req.Units, req.Lang)
		} else {
			errors = append(errors, fmt.Sprintf("Location %d: Either city or coordinates must be provided", i+1))
			continue
		}

		if err != nil {
			errors = append(errors, fmt.Sprintf("Location %d: %s", i+1, err.Error()))
			continue
		}

		results = append(results, weather)
	}

	response := map[string]interface{}{
		"results": results,
		"count":   len(results),
	}

	if len(errors) > 0 {
		response["errors"] = errors
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Multiple weather data retrieved", response))
}

// GetWeatherHistory handles historical weather data requests (placeholder)
func (h *Handlers) GetWeatherHistory(c *gin.Context) {
	// This is a placeholder for historical weather data
	// OpenWeatherMap's free plan doesn't include historical data
	// This would require a paid plan or different API
	
	c.JSON(http.StatusNotImplemented, models.NewErrorResponse(
		"NOT_IMPLEMENTED",
		"Historical weather data is not available with the current API plan",
		"This feature requires a paid OpenWeatherMap subscription",
	))
}

// GetWeatherAlerts handles weather alerts requests (placeholder)
func (h *Handlers) GetWeatherAlerts(c *gin.Context) {
	// This is a placeholder for weather alerts
	// OpenWeatherMap's free plan has limited alert functionality
	
	c.JSON(http.StatusNotImplemented, models.NewErrorResponse(
		"NOT_IMPLEMENTED",
		"Weather alerts are not available with the current API plan",
		"This feature requires a paid OpenWeatherMap subscription",
	))
}
