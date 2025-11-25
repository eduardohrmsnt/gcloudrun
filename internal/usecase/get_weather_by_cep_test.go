package usecase

import (
	"errors"
	"testing"

	"github.com/eduardohermesneto/gcloudrun/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockLocationGateway struct {
	mock.Mock
}

func (m *MockLocationGateway) GetLocation(cep string) (*entity.Location, error) {
	args := m.Called(cep)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Location), args.Error(1)
}

type MockWeatherGateway struct {
	mock.Mock
}

func (m *MockWeatherGateway) GetWeather(city string) (*entity.Weather, error) {
	args := m.Called(city)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Weather), args.Error(1)
}

func TestGetWeatherByCEPUseCase_Execute_Success(t *testing.T) {
	locationGateway := new(MockLocationGateway)
	weatherGateway := new(MockWeatherGateway)

	useCase := NewGetWeatherByCEPUseCase(locationGateway, weatherGateway)

	location := &entity.Location{
		CEP:        "01001000",
		City:       "São Paulo",
		State:      "SP",
		Localidade: "São Paulo",
	}

	weather := &entity.Weather{
		TempC: 25.0,
		TempF: 77.0,
		TempK: 298.0,
	}

	locationGateway.On("GetLocation", "01001000").Return(location, nil)
	weatherGateway.On("GetWeather", "São Paulo").Return(weather, nil)

	result, err := useCase.Execute("01001000")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 25.0, result.TempC)
	assert.Equal(t, 77.0, result.TempF)
	assert.Equal(t, 298.0, result.TempK)

	locationGateway.AssertExpectations(t)
	weatherGateway.AssertExpectations(t)
}

func TestGetWeatherByCEPUseCase_Execute_InvalidCEP(t *testing.T) {
	locationGateway := new(MockLocationGateway)
	weatherGateway := new(MockWeatherGateway)

	useCase := NewGetWeatherByCEPUseCase(locationGateway, weatherGateway)

	tests := []struct {
		name string
		cep  string
	}{
		{"CEP with less than 8 digits", "0100100"},
		{"CEP with more than 8 digits", "010010000"},
		{"CEP with letters", "0100100a"},
		{"CEP with special characters", "01001-000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := useCase.Execute(tt.cep)

			assert.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, entity.ErrInvalidZipcode, err)
		})
	}
}

func TestGetWeatherByCEPUseCase_Execute_CEPNotFound(t *testing.T) {
	locationGateway := new(MockLocationGateway)
	weatherGateway := new(MockWeatherGateway)

	useCase := NewGetWeatherByCEPUseCase(locationGateway, weatherGateway)

	locationGateway.On("GetLocation", "99999999").Return(nil, entity.ErrZipcodeNotFound)

	result, err := useCase.Execute("99999999")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, entity.ErrZipcodeNotFound, err)

	locationGateway.AssertExpectations(t)
}

func TestGetWeatherByCEPUseCase_Execute_WeatherAPIError(t *testing.T) {
	locationGateway := new(MockLocationGateway)
	weatherGateway := new(MockWeatherGateway)

	useCase := NewGetWeatherByCEPUseCase(locationGateway, weatherGateway)

	location := &entity.Location{
		CEP:        "01001000",
		City:       "São Paulo",
		State:      "SP",
		Localidade: "São Paulo",
	}

	locationGateway.On("GetLocation", "01001000").Return(location, nil)
	weatherGateway.On("GetWeather", "São Paulo").Return(nil, errors.New("weather api error"))

	result, err := useCase.Execute("01001000")

	assert.Error(t, err)
	assert.Nil(t, result)

	locationGateway.AssertExpectations(t)
	weatherGateway.AssertExpectations(t)
}
