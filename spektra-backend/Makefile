.PHONY: run build dev test clean install migrate-up migrate-down seed

# Run the application
run:
	go run main.go

# Build the application
build:
	go build -o bin/spektra-backend main.go

# Development mode with hot reload (requires air)
dev:
	air

# Install dependencies
install:
	go mod download
	go mod tidy

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf tmp/

# Database migration up (create/update tables)
migrate-up:
	go run cmd/migrate/main.go up

# Drop all tables and re-run migrations
migrate-fresh:
	go run cmd/migrate/main.go fresh

# Drop all tables
migrate-reset:
	go run cmd/migrate/main.go reset

# Check migration status
migrate-status:
	go run cmd/migrate/main.go status

# Seed database
seed:
	go run cmd/seed/main.go

# Generate swagger docs (requires swag)
swagger:
	swag init -g main.go

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Help
help:
	@echo "Available commands:"
	@echo "  make run             - Run the application"
	@echo "  make build           - Build the application"
	@echo "  make dev             - Run with hot reload (requires air)"
	@echo "  make install         - Install dependencies"
	@echo "  make test            - Run tests"
	@echo "  make clean           - Clean build artifacts"
	@echo ""
	@echo "Database Commands:"
	@echo "  make migrate-up      - Run migrations (create/update tables)"
	@echo "  make migrate-fresh   - Drop all tables and re-run migrations"
	@echo "  make migrate-reset   - Drop all tables"
	@echo "  make migrate-status  - Check migration status"
	@echo "  make seed            - Seed database with sample data"
	@echo ""
	@echo "Other Commands:"
	@echo "  make swagger         - Generate swagger docs"
	@echo "  make fmt             - Format code"
	@echo "  make lint            - Lint code"
