package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eduardohermesneto/gcloudrun/internal/entity"
	"github.com/eduardohermesneto/gcloudrun/internal/usecase"
	"github.com/go-chi/chi/v5"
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

func setupRouter(controller *WeatherController) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/weather/{cep}", controller.GetWeatherByCEP)
	return r
}

func TestWeatherController_GetWeatherByCEP_Success(t *testing.T) {
	locationGateway := new(MockLocationGateway)
	weatherGateway := new(MockWeatherGateway)

	location := &entity.Location{
		CEP:        "01001000",
		City:       "São Paulo",
		State:      "SP",
		Localidade: "São Paulo",
	}

	weather := &entity.Weather{
		TempC: 28.5,
		TempF: 83.3,
		TempK: 301.5,
	}

	locationGateway.On("GetLocation", "01001000").Return(location, nil)
	weatherGateway.On("GetWeather", "São Paulo").Return(weather, nil)

	useCase := usecase.NewGetWeatherByCEPUseCase(locationGateway, weatherGateway)
	controller := NewWeatherController(useCase)
	router := setupRouter(controller)

	req := httptest.NewRequest(http.MethodGet, "/weather/01001000", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response WeatherResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, 28.5, response.TempC)
	assert.Equal(t, 83.3, response.TempF)
	assert.Equal(t, 301.5, response.TempK)

	locationGateway.AssertExpectations(t)
	weatherGateway.AssertExpectations(t)
}

func TestWeatherController_GetWeatherByCEP_InvalidZipcode(t *testing.T) {
	locationGateway := new(MockLocationGateway)
	weatherGateway := new(MockWeatherGateway)

	useCase := usecase.NewGetWeatherByCEPUseCase(locationGateway, weatherGateway)
	controller := NewWeatherController(useCase)
	router := setupRouter(controller)

	req := httptest.NewRequest(http.MethodGet, "/weather/0100100", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

	var response ErrorResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, "invalid zipcode", response.Message)
}

func TestWeatherController_GetWeatherByCEP_ZipcodeNotFound(t *testing.T) {
	locationGateway := new(MockLocationGateway)
	weatherGateway := new(MockWeatherGateway)

	locationGateway.On("GetLocation", "99999999").Return(nil, entity.ErrZipcodeNotFound)

	useCase := usecase.NewGetWeatherByCEPUseCase(locationGateway, weatherGateway)
	controller := NewWeatherController(useCase)
	router := setupRouter(controller)

	req := httptest.NewRequest(http.MethodGet, "/weather/99999999", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var response ErrorResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, "can not find zipcode", response.Message)

	locationGateway.AssertExpectations(t)
}

func TestWeatherController_GetWeatherByCEP_InternalError(t *testing.T) {
	locationGateway := new(MockLocationGateway)
	weatherGateway := new(MockWeatherGateway)

	locationGateway.On("GetLocation", "01001000").Return(nil, errors.New("internal error"))

	useCase := usecase.NewGetWeatherByCEPUseCase(locationGateway, weatherGateway)
	controller := NewWeatherController(useCase)
	router := setupRouter(controller)

	req := httptest.NewRequest(http.MethodGet, "/weather/01001000", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response ErrorResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, "internal server error", response.Message)

	locationGateway.AssertExpectations(t)
}

