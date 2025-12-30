.PHONY: dev dev-backend dev-frontend build clean

# Development - runs both backend and frontend
dev:
	@echo "Starting development servers..."
	@make -j2 dev-backend dev-frontend

dev-backend:
	cd backend && air

dev-frontend:
	cd frontend && pnpm dev --host

# Build for production
build: build-backend build-frontend

build-backend:
	cd backend && go build -o ../dist/server .

build-frontend:
	cd frontend && pnpm build

# Clean build artifacts
clean:
	rm -rf dist
	rm -rf frontend/.svelte-kit
	rm -rf frontend/build
	rm -rf backend/tmp

# Install dependencies
install:
	cd backend && go mod tidy
	cd frontend && pnpm install

# Run backend only (with hot reload)
backend:
	cd backend && air

# Run frontend only
frontend:
	cd frontend && pnpm dev --host
