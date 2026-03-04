.PHONY: build up down logs ping ping-nginx restart push clean

# Build all services
build:
	@docker compose build

# Start all services
up:
	@docker compose up -d
	@echo "Waiting for services to be healthy..."
	@sleep 5
	@docker compose ps

# Stop all services
down:
	@docker compose down

# View logs
logs:
	@docker compose logs -f

# View logs for specific service
logs-gateway:
	@docker compose logs -f gateway

logs-nginx:
	@docker compose logs -f nginx

# Restart services
restart:
	@docker compose restart

# Health check
health:
	@echo "Nginx Health:"
	@curl -s http://localhost/health


# Test authentication
test-auth:
	@echo "Testing login..."
	@curl -s -X POST http://localhost/auth/login \
		-H "Content-Type: application/json" \
		-d '{"username":"admin","password":"admin123"}' \
		-c /tmp/cookies.txt
	@echo ""
	@echo "Testing protected endpoint with cookie..."
	@curl -s http://localhost/api/me -b /tmp/cookies.txt

# Test caching (run auth first)
test-cache:
	@echo "First request (should be MISS)..."
	@curl -s -I http://localhost/api/me -b /tmp/cookies.txt | grep -i "X-Cache-Status"
	@echo "Second request (should be HIT)..."
	@curl -s -I http://localhost/api/me -b /tmp/cookies.txt | grep -i "X-Cache-Status"

# Quick test
ping:
	@curl -s http://localhost/health

# Git add, commit, push
push:
	@git add .
	@git commit -m "$(m)"
	@git push

# Clean up
clean:
	@docker compose down -v
	@rm -f /tmp/cookies.txt


rebuild-nginx:
	@docker compose build nginx
	@docker compose up -d nginx

