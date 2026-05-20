.PHONY: build run test clean docker-build docker-up docker-down fmt vet lint

APP_NAME=backend-assignment
MAIN=./cmd/main.go

## build: Build the application binary
build:
	go build -o bin/$(APP_NAME) $(MAIN)

## run: Run the application locally
run:
	go run $(MAIN)

## test: Run all tests with verbose output
test:
	go test -v -race -count=1 ./...

## test-cover: Run tests with coverage report
test-cover:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

## fmt: Format Go source files
fmt:
	go fmt ./...

## vet: Run go vet
vet:
	go vet ./...

## clean: Remove build artifacts
clean:
	rm -rf bin/ coverage.out coverage.html

## docker-build: Build Docker image
docker-build:
	docker-compose build

## docker-up: Start services via Docker Compose
docker-up:
	docker-compose up -d

## docker-down: Stop Docker Compose services
docker-down:
	docker-compose down

## deps: Download and tidy dependencies
deps:
	go mod download
	go mod tidy

## help: Show this help message
help:
	@echo "Available targets:"
	@grep -E '^## ' Makefile | sed 's/## /  /'
