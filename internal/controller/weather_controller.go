package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/eduardohermesneto/gcloudrun/internal/entity"
	"github.com/eduardohermesneto/gcloudrun/internal/usecase"
	"github.com/go-chi/chi/v5"
)

type WeatherController struct {
	getWeatherUseCase *usecase.GetWeatherByCEPUseCase
}

type WeatherResponse struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

func NewWeatherController(getWeatherUseCase *usecase.GetWeatherByCEPUseCase) *WeatherController {
	return &WeatherController{
		getWeatherUseCase: getWeatherUseCase,
	}
}

func (c *WeatherController) GetWeatherByCEP(w http.ResponseWriter, r *http.Request) {
	cep := chi.URLParam(r, "cep")

	weather, err := c.getWeatherUseCase.Execute(cep)
	if err != nil {
		c.handleError(w, err)
		return
	}

	response := WeatherResponse{
		TempC: weather.TempC,
		TempF: weather.TempF,
		TempK: weather.TempK,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (c *WeatherController) handleError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	if errors.Is(err, entity.ErrInvalidZipcode) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "invalid zipcode"})
		return
	}

	if errors.Is(err, entity.ErrZipcodeNotFound) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "can not find zipcode"})
		return
	}

	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(ErrorResponse{Message: "internal server error"})
}

