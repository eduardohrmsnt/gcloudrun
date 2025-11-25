package gateway

import "github.com/eduardohermesneto/gcloudrun/internal/entity"

type LocationGateway interface {
	GetLocation(cep string) (*entity.Location, error)
}

type WeatherGateway interface {
	GetWeather(city string) (*entity.Weather, error)
}

