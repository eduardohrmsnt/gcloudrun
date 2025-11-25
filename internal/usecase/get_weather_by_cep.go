package usecase

import (
	"regexp"

	"github.com/eduardohermesneto/gcloudrun/internal/entity"
	"github.com/eduardohermesneto/gcloudrun/internal/gateway"
)

type GetWeatherByCEPUseCase struct {
	locationGateway gateway.LocationGateway
	weatherGateway  gateway.WeatherGateway
}

func NewGetWeatherByCEPUseCase(
	locationGateway gateway.LocationGateway,
	weatherGateway gateway.WeatherGateway,
) *GetWeatherByCEPUseCase {
	return &GetWeatherByCEPUseCase{
		locationGateway: locationGateway,
		weatherGateway:  weatherGateway,
	}
}

func (uc *GetWeatherByCEPUseCase) Execute(cep string) (*entity.Weather, error) {
	if !uc.isValidCEP(cep) {
		return nil, entity.ErrInvalidZipcode
	}

	location, err := uc.locationGateway.GetLocation(cep)
	if err != nil {
		return nil, err
	}

	weather, err := uc.weatherGateway.GetWeather(location.City)
	if err != nil {
		return nil, err
	}

	return weather, nil
}

func (uc *GetWeatherByCEPUseCase) isValidCEP(cep string) bool {
	matched, _ := regexp.MatchString(`^\d{8}$`, cep)
	return matched
}
