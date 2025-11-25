.PHONY: help build test test-coverage run docker-build docker-up docker-down clean

help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage"
	@echo "  run            - Run the application locally"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-up      - Start services with docker-compose"
	@echo "  docker-down    - Stop services with docker-compose"
	@echo "  clean          - Clean build artifacts"

build:
	go build -o main ./cmd/api

test:
	go test ./... -v

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

run:
	go run cmd/api/main.go

docker-build:
	docker build -t weather-api:latest .

docker-up:
	docker-compose up --build

docker-down:
	docker-compose down

clean:
	rm -f main coverage.out
	go clean

