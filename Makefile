# Makefile for Golang Gin API project

# Variables
APP_NAME := golang-gin-api
DOCKER_COMPOSE := docker-compose
DOCKER_COMPOSE_PROD := docker-compose -f docker-compose.yml -f docker-compose.prod.yml
GO_FILES := $(shell find . -name '*.go' -type f -not -path "./vendor/*")
TEST_PACKAGES := ./tests/...

# Colors for output
RED := \033[0;31m
GREEN := \033[0;32m
YELLOW := \033[0;33m
BLUE := \033[0;34m
NC := \033[0m # No Color

.PHONY: help build test clean dev prod stop logs shell db-shell lint format deps security-check

# Default target
help: ## Show this help message
	@echo "$(BLUE)$(APP_NAME) - Available commands:$(NC)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development commands
dev: ## Start development environment
	@echo "$(BLUE)Starting development environment...$(NC)"
	$(DOCKER_COMPOSE) up -d
	@echo "$(GREEN)Development environment started!$(NC)"
	@echo "API: http://localhost:8080"
	@echo "MongoDB Express: http://localhost:8081 (admin/admin123)"

dev-build: ## Build and start development environment
	@echo "$(BLUE)Building and starting development environment...$(NC)"
	$(DOCKER_COMPOSE) up -d --build
	@echo "$(GREEN)Development environment built and started!$(NC)"

dev-logs: ## Show development logs
	$(DOCKER_COMPOSE) logs -f

dev-stop: ## Stop development environment
	@echo "$(YELLOW)Stopping development environment...$(NC)"
	$(DOCKER_COMPOSE) down
	@echo "$(GREEN)Development environment stopped!$(NC)"

dev-clean: ## Stop and remove development containers, networks, and volumes
	@echo "$(YELLOW)Cleaning development environment...$(NC)"
	$(DOCKER_COMPOSE) down -v --remove-orphans
	docker system prune -f
	@echo "$(GREEN)Development environment cleaned!$(NC)"

# Production commands
prod: ## Start production environment
	@echo "$(BLUE)Starting production environment...$(NC)"
	@if [ ! -f .env.prod ]; then \
		echo "$(RED)Error: .env.prod file not found. Copy .env.prod.example and configure it.$(NC)"; \
		exit 1; \
	fi
	$(DOCKER_COMPOSE_PROD) --env-file .env.prod up -d
	@echo "$(GREEN)Production environment started!$(NC)"

prod-build: ## Build and start production environment
	@echo "$(BLUE)Building and starting production environment...$(NC)"
	$(DOCKER_COMPOSE_PROD) --env-file .env.prod up -d --build
	@echo "$(GREEN)Production environment built and started!$(NC)"

prod-logs: ## Show production logs
	$(DOCKER_COMPOSE_PROD) logs -f

prod-stop: ## Stop production environment
	@echo "$(YELLOW)Stopping production environment...$(NC)"
	$(DOCKER_COMPOSE_PROD) down
	@echo "$(GREEN)Production environment stopped!$(NC)"

# Build commands
build: ## Build the Go application
	@echo "$(BLUE)Building Go application...$(NC)"
	go build -o bin/$(APP_NAME) ./cmd/main.go
	@echo "$(GREEN)Build completed!$(NC)"

build-docker: ## Build Docker image
	@echo "$(BLUE)Building Docker image...$(NC)"
	docker build -t $(APP_NAME):latest .
	@echo "$(GREEN)Docker image built!$(NC)"

# Test commands
test: ## Run all tests
	@echo "$(BLUE)Running tests...$(NC)"
	go test -v -race -coverprofile=coverage.out $(TEST_PACKAGES)
	@echo "$(GREEN)Tests completed!$(NC)"

test-coverage: test ## Run tests with coverage report
	@echo "$(BLUE)Generating coverage report...$(NC)"
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(NC)"

test-integration: ## Run integration tests with Docker
	@echo "$(BLUE)Running integration tests...$(NC)"
	$(DOCKER_COMPOSE) -f docker-compose.test.yml up --build --abort-on-container-exit
	$(DOCKER_COMPOSE) -f docker-compose.test.yml down -v
	@echo "$(GREEN)Integration tests completed!$(NC)"

benchmark: ## Run benchmark tests
	@echo "$(BLUE)Running benchmarks...$(NC)"
	go test -bench=. -benchmem $(TEST_PACKAGES)
	@echo "$(GREEN)Benchmarks completed!$(NC)"

# Code quality commands
lint: ## Run linter
	@echo "$(BLUE)Running linter...$(NC)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "$(YELLOW)golangci-lint not installed. Installing...$(NC)"; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi
	@echo "$(GREEN)Linting completed!$(NC)"

format: ## Format Go code
	@echo "$(BLUE)Formatting Go code...$(NC)"
	go fmt ./...
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w $(GO_FILES); \
	else \
		echo "$(YELLOW)goimports not installed. Installing...$(NC)"; \
		go install golang.org/x/tools/cmd/goimports@latest; \
		goimports -w $(GO_FILES); \
	fi
	@echo "$(GREEN)Code formatted!$(NC)"

security-check: ## Run security checks
	@echo "$(BLUE)Running security checks...$(NC)"
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "$(YELLOW)gosec not installed. Installing...$(NC)"; \
		go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest; \
		gosec ./...; \
	fi
	@echo "$(GREEN)Security check completed!$(NC)"

# Dependency commands
deps: ## Download and tidy dependencies
	@echo "$(BLUE)Downloading dependencies...$(NC)"
	go mod download
	go mod tidy
	@echo "$(GREEN)Dependencies updated!$(NC)"

deps-update: ## Update all dependencies
	@echo "$(BLUE)Updating dependencies...$(NC)"
	go get -u ./...
	go mod tidy
	@echo "$(GREEN)Dependencies updated!$(NC)"

deps-vendor: ## Create vendor directory
	@echo "$(BLUE)Creating vendor directory...$(NC)"
	go mod vendor
	@echo "$(GREEN)Vendor directory created!$(NC)"

# Database commands
db-shell: ## Connect to MongoDB shell
	@echo "$(BLUE)Connecting to MongoDB shell...$(NC)"
	$(DOCKER_COMPOSE) exec mongo mongosh -u admin -p password123 --authenticationDatabase admin golang_gin_api

db-backup: ## Backup MongoDB database
	@echo "$(BLUE)Backing up MongoDB database...$(NC)"
	mkdir -p ./backups
	$(DOCKER_COMPOSE) exec mongo mongodump --uri="mongodb://admin:password123@localhost:27017/golang_gin_api?authSource=admin" --out=/backups/$(shell date +%Y%m%d_%H%M%S)
	@echo "$(GREEN)Database backup completed!$(NC)"

db-restore: ## Restore MongoDB database (requires BACKUP_DIR variable)
	@if [ -z "$(BACKUP_DIR)" ]; then \
		echo "$(RED)Error: BACKUP_DIR variable is required. Usage: make db-restore BACKUP_DIR=./backups/20231201_120000$(NC)"; \
		exit 1; \
	fi
	@echo "$(BLUE)Restoring MongoDB database from $(BACKUP_DIR)...$(NC)"
	$(DOCKER_COMPOSE) exec mongo mongorestore --uri="mongodb://admin:password123@localhost:27017/golang_gin_api?authSource=admin" --drop $(BACKUP_DIR)/golang_gin_api
	@echo "$(GREEN)Database restore completed!$(NC)"

# Utility commands
logs: ## Show application logs
	$(DOCKER_COMPOSE) logs -f api

shell: ## Access application container shell
	$(DOCKER_COMPOSE) exec api sh

clean: ## Clean build artifacts and temporary files
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean -cache -modcache -testcache
	@echo "$(GREEN)Clean completed!$(NC)"

install-tools: ## Install development tools
	@echo "$(BLUE)Installing development tools...$(NC)"
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	go install github.com/cosmtrek/air@latest
	@echo "$(GREEN)Development tools installed!$(NC)"

# Monitoring commands
monitor: ## Start monitoring stack (Prometheus + Grafana)
	@echo "$(BLUE)Starting monitoring stack...$(NC)"
	$(DOCKER_COMPOSE) --profile monitoring up -d
	@echo "$(GREEN)Monitoring stack started!$(NC)"
	@echo "Prometheus: http://localhost:9090"
	@echo "Grafana: http://localhost:3000 (admin/admin)"

# Documentation commands
docs: ## Generate API documentation
	@echo "$(BLUE)Generating API documentation...$(NC)"
	@if command -v swag >/dev/null 2>&1; then \
		swag init -g cmd/main.go; \
	else \
		echo "$(YELLOW)swag not installed. Install with: go install github.com/swaggo/swag/cmd/swag@latest$(NC)"; \
	fi
	@echo "$(GREEN)API documentation generated!$(NC)"

# Health check
health: ## Check application health
	@echo "$(BLUE)Checking application health...$(NC)"
	@curl -f http://localhost:8080/health || echo "$(RED)Application is not healthy$(NC)"

# Quick start
quick-start: deps build-docker dev ## Quick start for new developers
	@echo "$(GREEN)Quick start completed! The application is running at http://localhost:8080$(NC)"
	@echo "$(BLUE)Available endpoints:$(NC)"
	@echo "  - Health: http://localhost:8080/health"
	@echo "  - API Docs: http://localhost:8080/docs"
	@echo "  - MongoDB Express: http://localhost:8081"
