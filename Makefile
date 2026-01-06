.PHONY: dev dev-backend dev-frontend build docker-build docker-run clean

# Development
dev:
	@echo "Starting development servers..."
	@make dev-backend &
	@make dev-frontend

dev-backend:
	@echo "Starting backend..."
	@cd backend && JWT_SECRET=development-secret-key-32-chars- ENCRYPTION_KEY=development-encryption-key-32b ADMIN_PASSWORD=admin go run main.go

dev-frontend:
	@echo "Starting frontend..."
	@cd frontend && npm run dev

# Install dependencies
install:
	@echo "Installing dependencies..."
	@cd frontend && npm install
	@cd backend && go mod download

# Build
build: build-frontend build-backend

build-frontend:
	@echo "Building frontend..."
	@cd frontend && npm run build

build-backend:
	@echo "Building backend..."
	@cd backend && CGO_ENABLED=1 go build -ldflags="-s -w" -o ../bin/mongo-admin .

# Docker
docker-build:
	@echo "Building Docker image..."
	@docker build -t mongo-admin:latest .

docker-run:
	@echo "Running Docker container..."
	@docker-compose up -d

docker-stop:
	@echo "Stopping Docker container..."
	@docker-compose down

# With local MongoDB for testing
docker-dev:
	@echo "Starting with local MongoDB..."
	@docker-compose --profile dev up -d

# Clean
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -rf backend/static/
	@rm -rf frontend/node_modules/.cache

# Help
help:
	@echo "Available commands:"
	@echo "  make dev            - Start development servers"
	@echo "  make dev-backend    - Start backend only"
	@echo "  make dev-frontend   - Start frontend only"
	@echo "  make install        - Install dependencies"
	@echo "  make build          - Build for production"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-run     - Run with Docker Compose"
	@echo "  make docker-dev     - Run with local MongoDB"
	@echo "  make clean          - Clean build artifacts"
