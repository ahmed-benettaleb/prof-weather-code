package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"golang-gin-api/internal/config"
	"golang-gin-api/internal/models"
)

// WeatherService handles weather-related operations
type WeatherService struct {
	config     *config.Config
	httpClient *http.Client
}

// NewWeatherService creates a new weather service
func NewWeatherService(cfg *config.Config) *WeatherService {
	return &WeatherService{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetCurrentWeather gets current weather data
func (s *WeatherService) GetCurrentWeather(ctx context.Context, req *models.WeatherRequest) (*models.WeatherResponse, error) {
	if s.config.OpenWeather.APIKey == "" {
		return nil, fmt.Errorf("OpenWeatherMap API key is not configured")
	}

	// Build URL parameters
	params := url.Values{}
	params.Set("appid", s.config.OpenWeather.APIKey)

	// Set location parameters
	if req.City != "" {
		query := req.City
		if req.Country != "" {
			query += "," + req.Country
		}
		params.Set("q", query)
	} else if req.Lat != 0 && req.Lon != 0 {
		params.Set("lat", fmt.Sprintf("%.6f", req.Lat))
		params.Set("lon", fmt.Sprintf("%.6f", req.Lon))
	} else {
		return nil, fmt.Errorf("either city or coordinates must be provided")
	}

	// Set units (default to metric)
	units := req.Units
	if units == "" {
		units = "metric"
	}
	params.Set("units", units)

	// Set language
	if req.Lang != "" {
		params.Set("lang", req.Lang)
	}

	// Build request URL
	requestURL := fmt.Sprintf("%s/weather?%s", s.config.OpenWeather.BaseURL, params.Encode())

	// Make HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenWeatherMap API returned status %d", resp.StatusCode)
	}

	// Parse response
	var owmResp models.OpenWeatherMapResponse
	if err := json.NewDecoder(resp.Body).Decode(&owmResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to our response format
	weatherResp := s.convertToWeatherResponse(&owmResp, units)

	return weatherResp, nil
}

// GetWeatherForecast gets weather forecast data
func (s *WeatherService) GetWeatherForecast(ctx context.Context, req *models.ForecastRequest) (*models.ForecastResponse, error) {
	if s.config.OpenWeather.APIKey == "" {
		return nil, fmt.Errorf("OpenWeatherMap API key is not configured")
	}

	// Build URL parameters
	params := url.Values{}
	params.Set("appid", s.config.OpenWeather.APIKey)

	// Set location parameters
	if req.City != "" {
		query := req.City
		if req.Country != "" {
			query += "," + req.Country
		}
		params.Set("q", query)
	} else if req.Lat != 0 && req.Lon != 0 {
		params.Set("lat", fmt.Sprintf("%.6f", req.Lat))
		params.Set("lon", fmt.Sprintf("%.6f", req.Lon))
	} else {
		return nil, fmt.Errorf("either city or coordinates must be provided")
	}

	// Set units (default to metric)
	units := req.Units
	if units == "" {
		units = "metric"
	}
	params.Set("units", units)

	// Set language
	if req.Lang != "" {
		params.Set("lang", req.Lang)
	}

	// Set number of days (default to 5)
	days := req.Days
	if days == 0 {
		days = 5
	}
	params.Set("cnt", fmt.Sprintf("%d", days*8)) // 8 forecasts per day (3-hour intervals)

	// Build request URL for 5-day forecast
	requestURL := fmt.Sprintf("%s/forecast?%s", s.config.OpenWeather.BaseURL, params.Encode())

	// Make HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenWeatherMap API returned status %d", resp.StatusCode)
	}

	// Parse response
	var forecastResp struct {
		List []models.OpenWeatherMapResponse `json:"list"`
		City struct {
			Name    string `json:"name"`
			Country string `json:"country"`
			Coord   models.Coord `json:"coord"`
			Timezone int `json:"timezone"`
		} `json:"city"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&forecastResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to our response format
	response := &models.ForecastResponse{
		Location: models.LocationInfo{
			Name:      forecastResp.City.Name,
			Country:   forecastResp.City.Country,
			Latitude:  forecastResp.City.Coord.Lat,
			Longitude: forecastResp.City.Coord.Lon,
			Timezone:  forecastResp.City.Timezone,
		},
		Timestamp: time.Now().Unix(),
		Source:    "OpenWeatherMap",
	}

	// Group forecasts by day and take the first forecast for each day
	dailyForecasts := make(map[string]models.ForecastItem)
	
	for _, item := range forecastResp.List {
		date := time.Unix(item.Dt, 0).Format("2006-01-02")
		
		if _, exists := dailyForecasts[date]; !exists {
			forecastItem := models.ForecastItem{
				Date:      date,
				Timestamp: item.Dt,
				Temperature: models.TemperatureInfo{
					Day:     item.Main.Temp,
					Min:     item.Main.TempMin,
					Max:     item.Main.TempMax,
					Night:   item.Main.Temp, // Simplified
					Evening: item.Main.Temp, // Simplified
					Morning: item.Main.Temp, // Simplified
				},
				Weather:  item.Weather,
				Humidity: item.Main.Humidity,
				Pressure: item.Main.Pressure,
				Wind: models.WindInfo{
					Speed:     item.Wind.Speed,
					Direction: item.Wind.Deg,
					Gust:      item.Wind.Gust,
				},
				Clouds: item.Clouds.All,
				Rain:   item.Rain,
				Snow:   item.Snow,
			}
			
			dailyForecasts[date] = forecastItem
		}
	}

	// Convert map to slice
	for _, forecast := range dailyForecasts {
		response.Forecast = append(response.Forecast, forecast)
	}

	return response, nil
}

// GetWeatherByCoordinates gets weather data by coordinates
func (s *WeatherService) GetWeatherByCoordinates(ctx context.Context, lat, lon float64, units, lang string) (*models.WeatherResponse, error) {
	req := &models.WeatherRequest{
		Lat:   lat,
		Lon:   lon,
		Units: units,
		Lang:  lang,
	}
	
	return s.GetCurrentWeather(ctx, req)
}

// GetWeatherByCity gets weather data by city name
func (s *WeatherService) GetWeatherByCity(ctx context.Context, city, country, units, lang string) (*models.WeatherResponse, error) {
	req := &models.WeatherRequest{
		City:    city,
		Country: country,
		Units:   units,
		Lang:    lang,
	}
	
	return s.GetCurrentWeather(ctx, req)
}

// SearchCities searches for cities (simplified implementation)
func (s *WeatherService) SearchCities(ctx context.Context, query string, limit int) ([]map[string]interface{}, error) {
	// This is a simplified implementation
	// In a real application, you might use OpenWeatherMap's Geocoding API
	// or maintain a database of cities
	
	cities := []map[string]interface{}{
		{"name": "London", "country": "GB", "lat": 51.5074, "lon": -0.1278},
		{"name": "New York", "country": "US", "lat": 40.7128, "lon": -74.0060},
		{"name": "Tokyo", "country": "JP", "lat": 35.6762, "lon": 139.6503},
		{"name": "Paris", "country": "FR", "lat": 48.8566, "lon": 2.3522},
		{"name": "Sydney", "country": "AU", "lat": -33.8688, "lon": 151.2093},
	}
	
	// Simple filtering based on query
	var results []map[string]interface{}
	for _, city := range cities {
		if len(results) >= limit {
			break
		}
		
		name := city["name"].(string)
		if len(name) >= len(query) && name[:len(query)] == query {
			results = append(results, city)
		}
	}
	
	return results, nil
}

// convertToWeatherResponse converts OpenWeatherMap response to our format
func (s *WeatherService) convertToWeatherResponse(owmResp *models.OpenWeatherMapResponse, units string) *models.WeatherResponse {
	var description string
	if len(owmResp.Weather) > 0 {
		description = owmResp.Weather[0].Description
	}

	return &models.WeatherResponse{
		Location: models.LocationInfo{
			Name:      owmResp.Name,
			Country:   owmResp.Sys.Country,
			Latitude:  owmResp.Coord.Lat,
			Longitude: owmResp.Coord.Lon,
			Timezone:  owmResp.Timezone,
		},
		Current: models.CurrentWeather{
			Temperature: owmResp.Main.Temp,
			FeelsLike:   owmResp.Main.FeelsLike,
			Humidity:    owmResp.Main.Humidity,
			Pressure:    owmResp.Main.Pressure,
			Visibility:  owmResp.Visibility,
			UVIndex:     0, // Not available in current weather API
			Clouds:      owmResp.Clouds.All,
			Wind: models.WindInfo{
				Speed:     owmResp.Wind.Speed,
				Direction: owmResp.Wind.Deg,
				Gust:      owmResp.Wind.Gust,
			},
			Weather: owmResp.Weather,
			Sunrise: owmResp.Sys.Sunrise,
			Sunset:  owmResp.Sys.Sunset,
		},
		Description: description,
		Timestamp:   time.Now().Unix(),
		Source:      "OpenWeatherMap",
	}
}

// ValidateWeatherRequest validates weather request parameters
func (s *WeatherService) ValidateWeatherRequest(req *models.WeatherRequest) error {
	if req.City == "" && (req.Lat == 0 || req.Lon == 0) {
		return fmt.Errorf("either city or coordinates must be provided")
	}
	
	if req.Units != "" && req.Units != "metric" && req.Units != "imperial" && req.Units != "kelvin" {
		return fmt.Errorf("invalid units parameter. Must be one of: metric, imperial, kelvin")
	}
	
	if req.Lat != 0 && (req.Lat < -90 || req.Lat > 90) {
		return fmt.Errorf("latitude must be between -90 and 90")
	}
	
	if req.Lon != 0 && (req.Lon < -180 || req.Lon > 180) {
		return fmt.Errorf("longitude must be between -180 and 180")
	}
	
	return nil
}
