package models

// WeatherRequest represents the request parameters for weather data
type WeatherRequest struct {
	City    string  `form:"city" json:"city" binding:"required_without_all=Lat Lon,min=1"`
	Country string  `form:"country" json:"country"`
	Lat     float64 `form:"lat" json:"lat" binding:"required_without_all=City,latitude"`
	Lon     float64 `form:"lon" json:"lon" binding:"required_without_all=City,longitude"`
	Units   string  `form:"units" json:"units" binding:"omitempty,oneof=metric imperial kelvin"`
	Lang    string  `form:"lang" json:"lang"`
}

// WeatherResponse represents the weather data response
type WeatherResponse struct {
	Location    LocationInfo    `json:"location"`
	Current     CurrentWeather  `json:"current"`
	Description string          `json:"description"`
	Timestamp   int64           `json:"timestamp"`
	Source      string          `json:"source"`
}

// LocationInfo represents location information
type LocationInfo struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  int     `json:"timezone"`
}

// CurrentWeather represents current weather conditions
type CurrentWeather struct {
	Temperature     float64       `json:"temperature"`
	FeelsLike       float64       `json:"feels_like"`
	Humidity        int           `json:"humidity"`
	Pressure        int           `json:"pressure"`
	Visibility      int           `json:"visibility"`
	UVIndex         float64       `json:"uv_index"`
	Clouds          int           `json:"clouds"`
	Wind            WindInfo      `json:"wind"`
	Weather         []WeatherInfo `json:"weather"`
	Sunrise         int64         `json:"sunrise"`
	Sunset          int64         `json:"sunset"`
}

// WindInfo represents wind information
type WindInfo struct {
	Speed     float64 `json:"speed"`
	Direction int     `json:"direction"`
	Gust      float64 `json:"gust,omitempty"`
}

// WeatherInfo represents weather condition information
type WeatherInfo struct {
	ID          int    `json:"id"`
	Main        string `json:"main"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// ForecastRequest represents the request parameters for weather forecast
type ForecastRequest struct {
	City    string  `form:"city" json:"city" binding:"required_without_all=Lat Lon,min=1"`
	Country string  `form:"country" json:"country"`
	Lat     float64 `form:"lat" json:"lat" binding:"required_without_all=City,latitude"`
	Lon     float64 `form:"lon" json:"lon" binding:"required_without_all=City,longitude"`
	Units   string  `form:"units" json:"units" binding:"omitempty,oneof=metric imperial kelvin"`
	Lang    string  `form:"lang" json:"lang"`
	Days    int     `form:"days" json:"days" binding:"omitempty,min=1,max=5"`
}

// ForecastResponse represents the weather forecast response
type ForecastResponse struct {
	Location  LocationInfo   `json:"location"`
	Forecast  []ForecastItem `json:"forecast"`
	Timestamp int64          `json:"timestamp"`
	Source    string         `json:"source"`
}

// ForecastItem represents a single forecast item
type ForecastItem struct {
	Date        string         `json:"date"`
	Timestamp   int64          `json:"timestamp"`
	Temperature TemperatureInfo `json:"temperature"`
	Weather     []WeatherInfo  `json:"weather"`
	Humidity    int            `json:"humidity"`
	Pressure    int            `json:"pressure"`
	Wind        WindInfo       `json:"wind"`
	Clouds      int            `json:"clouds"`
	Rain        RainInfo       `json:"rain,omitempty"`
	Snow        SnowInfo       `json:"snow,omitempty"`
}

// TemperatureInfo represents temperature information for forecast
type TemperatureInfo struct {
	Day     float64 `json:"day"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Night   float64 `json:"night"`
	Evening float64 `json:"evening"`
	Morning float64 `json:"morning"`
}

// RainInfo represents rain information
type RainInfo struct {
	OneHour   float64 `json:"1h,omitempty"`
	ThreeHour float64 `json:"3h,omitempty"`
}

// SnowInfo represents snow information
type SnowInfo struct {
	OneHour   float64 `json:"1h,omitempty"`
	ThreeHour float64 `json:"3h,omitempty"`
}

// OpenWeatherMapResponse represents the raw response from OpenWeatherMap API
type OpenWeatherMapResponse struct {
	Coord      Coord                    `json:"coord"`
	Weather    []WeatherInfo            `json:"weather"`
	Base       string                   `json:"base"`
	Main       OpenWeatherMapMain       `json:"main"`
	Visibility int                      `json:"visibility"`
	Wind       OpenWeatherMapWind       `json:"wind"`
	Clouds     OpenWeatherMapClouds     `json:"clouds"`
	Rain       RainInfo                 `json:"rain,omitempty"`
	Snow       SnowInfo                 `json:"snow,omitempty"`
	Dt         int64                    `json:"dt"`
	Sys        OpenWeatherMapSys        `json:"sys"`
	Timezone   int                      `json:"timezone"`
	ID         int                      `json:"id"`
	Name       string                   `json:"name"`
	Cod        int                      `json:"cod"`
}

// Coord represents coordinates
type Coord struct {
	Lon float64 `json:"lon"`
	Lat float64 `json:"lat"`
}

// OpenWeatherMapMain represents main weather data from OpenWeatherMap
type OpenWeatherMapMain struct {
	Temp      float64 `json:"temp"`
	FeelsLike float64 `json:"feels_like"`
	TempMin   float64 `json:"temp_min"`
	TempMax   float64 `json:"temp_max"`
	Pressure  int     `json:"pressure"`
	Humidity  int     `json:"humidity"`
}

// OpenWeatherMapWind represents wind data from OpenWeatherMap
type OpenWeatherMapWind struct {
	Speed float64 `json:"speed"`
	Deg   int     `json:"deg"`
	Gust  float64 `json:"gust,omitempty"`
}

// OpenWeatherMapClouds represents cloud data from OpenWeatherMap
type OpenWeatherMapClouds struct {
	All int `json:"all"`
}

// OpenWeatherMapSys represents system data from OpenWeatherMap
type OpenWeatherMapSys struct {
	Type    int    `json:"type"`
	ID      int    `json:"id"`
	Country string `json:"country"`
	Sunrise int64  `json:"sunrise"`
	Sunset  int64  `json:"sunset"`
}
