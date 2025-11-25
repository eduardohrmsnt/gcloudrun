package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/eduardohermesneto/gcloudrun/internal/entity"
	"github.com/eduardohermesneto/gcloudrun/pkg/temperature"
)

type WeatherAPIGateway struct {
	BaseURL string
	APIKey  string
}

type weatherAPIResponse struct {
	Location struct {
		Name string `json:"name"`
	} `json:"location"`
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

func NewWeatherAPIGateway(apiKey string) *WeatherAPIGateway {
	return &WeatherAPIGateway{
		BaseURL: "https://api.weatherapi.com/v1",
		APIKey:  apiKey,
	}
}

func (g *WeatherAPIGateway) GetWeather(city string) (*entity.Weather, error) {
	encodedCity := url.QueryEscape(city)
	url := fmt.Sprintf("%s/current.json?key=%s&q=%s&aqi=no", g.BaseURL, g.APIKey, encodedCity)
	
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather api error: status %d", resp.StatusCode)
	}

	var result weatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	tempC := result.Current.TempC
	return &entity.Weather{
		TempC: tempC,
		TempF: temperature.CelsiusToFahrenheit(tempC),
		TempK: temperature.CelsiusToKelvin(tempC),
	}, nil
}

