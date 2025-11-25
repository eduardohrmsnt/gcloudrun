package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/eduardohermesneto/gcloudrun/internal/controller"
	"github.com/eduardohermesneto/gcloudrun/internal/gateway"
	"github.com/eduardohermesneto/gcloudrun/internal/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	weatherAPIKey := os.Getenv("WEATHER_API_KEY")
	if weatherAPIKey == "" {
		log.Fatal("WEATHER_API_KEY environment variable is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	locationGateway := gateway.NewViaCEPGateway()
	weatherGateway := gateway.NewWeatherAPIGateway(weatherAPIKey)
	
	getWeatherUseCase := usecase.NewGetWeatherByCEPUseCase(locationGateway, weatherGateway)
	weatherController := controller.NewWeatherController(getWeatherUseCase)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	r.Get("/weather/{cep}", weatherController.GetWeatherByCEP)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Server starting on port %s", port)
	
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
