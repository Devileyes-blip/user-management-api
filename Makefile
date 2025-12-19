.PHONY: help install-sqlc sqlc migrate-up migrate-down build run docker-up docker-down test clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install-sqlc: ## Install SQLC
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

sqlc: ## Generate SQLC code
	sqlc generate

migrate-up: ## Run database migrations
	@echo "Running migrations..."
	@PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -U $(DB_USER) -d $(DB_NAME) -f db/migrations/001_create_users_table.sql

migrate-down: ## Rollback database migrations
	@echo "Rolling back migrations..."
	@PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -U $(DB_USER) -d $(DB_NAME) -c "DROP TABLE IF EXISTS users;"

build: ## Build the application
	go build -o bin/server cmd/server/main.go

run: ## Run the application
	go run cmd/server/main.go

docker-up: ## Start Docker containers
	docker-compose up -d

docker-down: ## Stop Docker containers
	docker-compose down

docker-logs: ## View Docker logs
	docker-compose logs -f

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts
	rm -rf bin/

# Development shortcuts
dev: docker-up ## Start development environment
	@echo "Development environment started!"
	@echo "API: http://localhost:3000"
	@echo "PostgreSQL: localhost:5432"
