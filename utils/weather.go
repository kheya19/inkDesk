package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ---------- Raw API response shapes ----------

type openMeteoWeatherResponse struct {
	Current struct {
		Temperature2m      float64 `json:"temperature_2m"`
		RelativeHumidity2m int     `json:"relative_humidity_2m"`
		WeatherCode        int     `json:"weather_code"`
	} `json:"current"`
	Daily struct {
		Time             []string  `json:"time"`
		WeatherCode      []int     `json:"weather_code"`
		Temperature2mMax []float64 `json:"temperature_2m_max"`
		Temperature2mMin []float64 `json:"temperature_2m_min"`
	} `json:"daily"`
}

type openMeteoAQIResponse struct {
	Current struct {
		USAQI int `json:"us_aqi"`
	} `json:"current"`
	Hourly struct {
		Time  []string `json:"time"`
		USAQI []int    `json:"us_aqi"`
	} `json:"hourly"`
}

// ---------- Clean, app-facing shapes ----------

type ForecastDay struct {
	Date string  `json:"date"`
	Code int     `json:"code"`
	High float64 `json:"high"`
	Low  float64 `json:"low"`
}

type AQIPoint struct {
	Time string `json:"time"`
	AQI  int    `json:"aqi"`
}

type WeatherResult struct {
	TempC       float64
	HumidityPct int
	Code        int
	HighC       float64
	LowC        float64
	Forecast    []ForecastDay
}

type AQIResult struct {
	Value int
	Label string
	Chart []AQIPoint
}

// ---------- Public functions ----------

var httpClient = &http.Client{Timeout: 10 * time.Second}

func FetchWeather(lat, lng float64) (*WeatherResult, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m,relative_humidity_2m,weather_code&daily=weather_code,temperature_2m_max,temperature_2m_min&timezone=auto&forecast_days=7",
		lat, lng,
	)

	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("weather request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather api returned status %d", resp.StatusCode)
	}

	var raw openMeteoWeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to parse weather response: %w", err)
	}

	forecast := make([]ForecastDay, 0, len(raw.Daily.Time))
	for i := range raw.Daily.Time {
		forecast = append(forecast, ForecastDay{
			Date: raw.Daily.Time[i],
			Code: raw.Daily.WeatherCode[i],
			High: raw.Daily.Temperature2mMax[i],
			Low:  raw.Daily.Temperature2mMin[i],
		})
	}

	var highToday, lowToday float64
	if len(raw.Daily.Temperature2mMax) > 0 {
		highToday = raw.Daily.Temperature2mMax[0]
		lowToday = raw.Daily.Temperature2mMin[0]
	}

	return &WeatherResult{
		TempC:       raw.Current.Temperature2m,
		HumidityPct: raw.Current.RelativeHumidity2m,
		Code:        raw.Current.WeatherCode,
		HighC:       highToday,
		LowC:        lowToday,
		Forecast:    forecast,
	}, nil
}

func FetchAQI(lat, lng float64) (*AQIResult, error) {
	url := fmt.Sprintf(
		"https://air-quality-api.open-meteo.com/v1/air-quality?latitude=%f&longitude=%f&current=us_aqi&hourly=us_aqi&timezone=auto&past_days=1&forecast_days=1",
		lat, lng,
	)

	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("aqi request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("aqi api returned status %d", resp.StatusCode)
	}

	var raw openMeteoAQIResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to parse aqi response: %w", err)
	}

	// keep only the last 24 hourly points
	chart := make([]AQIPoint, 0, 24)
	n := len(raw.Hourly.Time)
	start := 0
	if n > 24 {
		start = n - 24
	}
	for i := start; i < n; i++ {
		chart = append(chart, AQIPoint{
			Time: raw.Hourly.Time[i],
			AQI:  raw.Hourly.USAQI[i],
		})
	}

	return &AQIResult{
		Value: raw.Current.USAQI,
		Label: aqiLabel(raw.Current.USAQI),
		Chart: chart,
	}, nil
}

func aqiLabel(value int) string {
	switch {
	case value <= 50:
		return "Good"
	case value <= 100:
		return "Moderate"
	case value <= 150:
		return "Unhealthy for Sensitive Groups"
	case value <= 200:
		return "Unhealthy"
	case value <= 300:
		return "Very Unhealthy"
	default:
		return "Hazardous"
	}
}
