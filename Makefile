# Makefile for Pismo Assignment

# Variables
APP_NAME=Pismo-Tech-Assessment
DOCKER_COMPOSE_FILE=docker-compose.yml
MIGRATION_PATH=migrations
DB_URL=postgres://postgres:postgres@localhost:5432/pismo?sslmode=disable

# Default goal
.DEFAULT_GOAL := help

# Help target
help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

# Development targets
.PHONY: build run test clean deps

build: ## Build the application
	go build -o bin/$(APP_NAME) cmd/main.go

run: ## Run the application locally
	go run cmd/main.go

test: ## Run tests
	go test ./tests/... -v

test-coverage: ## Run tests with coverage
	go test ./tests/... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

deps: ## Download dependencies
	go mod download
	go mod tidy

clean: ## Clean build artifacts
	rm -f bin/$(APP_NAME)
	rm -f coverage.out coverage.html

# Docker targets
.PHONY: docker-build docker-run docker-stop docker-logs docker-clean

docker-build: ## Build Docker image
	docker-compose build

docker-run: ## Run application with Docker Compose
	docker-compose up -d

docker-stop: ## Stop Docker containers
	docker-compose down

docker-logs: ## View Docker logs
	docker-compose logs -f

docker-clean: ## Clean Docker containers and images
	docker-compose down -v
	docker system prune -f

# Database targets
.PHONY: db-up db-down db-reset

db-up: ## Start PostgreSQL database
	docker run --name pismo-postgres -e POSTGRES_DB=pismo -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -p 5432:5432 -d postgres:15-alpine

db-down: ## Stop PostgreSQL database
	docker stop pismo-postgres || true
	docker rm pismo-postgres || true

db-reset: db-down db-up ## Reset database
	sleep 5

# Swagger targets
.PHONY: swagger-generate swagger-serve

swagger-generate: ## Generate Swagger documentation
	swag init -g cmd/main.go -o docs/ --parseDependency --parseInternal

swagger-serve: ## Serve Swagger documentation
	swag init -g cmd/main.go -o docs/ --parseDependency --parseInternal
	@echo "Swagger documentation will be available at http://localhost:8080/swagger/index.html when the application is running"

# Linting and formatting targets
.PHONY: fmt lint vet

fmt: ## Format Go code
	go fmt ./...

lint: ## Run golint
	golint ./...

vet: ## Run go vet
	go vet ./...

# Development workflow targets
.PHONY: dev dev-setup dev-clean all

dev-setup: deps swagger-generate ## Set up development environment
	@echo "Development environment set up successfully"

dev: dev-setup run ## Run development server

dev-clean: clean docker-clean ## Clean development environment

all: deps test build ## Run all build steps

# start targets
.PHONY: start stop

start: docker-run ## start with Docker
	@echo "Application is starting..."
	@echo "API will be available at: http://localhost:8080"
	@echo "Swagger documentation: http://localhost:8080/swagger/index.html"
	@echo "Health check: http://localhost:8080/health"

stop: docker-stop ## stop Docker containers

# CI/CD targets
.PHONY: ci

ci: deps test build ## Run CI/CD pipeline 