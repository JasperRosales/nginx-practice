# Setup Guide

This guide covers setting up the microservices application with Nginx reverse proxy.

## Prerequisites

- Docker
- Docker Compose
- Make (optional, but recommended)
- curl (for testing)

## Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                        Nginx                            │
│                      (Port 80)                          │
│         Reverse Proxy / Load Balancer / Cache           │
└─────────────────────────────────────────────────────────┘
           │                  │                  │
           ▼                  ▼                  ▼
    ┌────────────┐    ┌────────────┐    ┌────────────┐
    │ User       │    │ Order      │    │ Payment    │
    │ Service    │    │ Service    │    │ Service    │
    │ (Port 8081)│    │ (Port 8082)│    │ (Port 8083)│
    └────────────┘    └────────────┘    └────────────┘
```

## Quick Start

### 1. Build and Start Services

```bash
make build
make up
```

### 2. Verify Services

```bash
make health
```

Expected output:
```
Nginx Health:
api is healthy

Gateway Health:
{"status":"ok","service":"user"}
```

### 3. Test Authentication

```bash
make test-auth
```

### 4. Test Caching

```bash
make test-cache
```

## Manual Commands

### Starting Services

```bash
docker compose up -d
```

### Stopping Services

```bash
docker compose down
```

### Viewing Logs

```bash
# All services
docker compose logs -f

# Specific service
docker compose logs -f nginx
docker compose logs -f user-service
```

## Service URLs

| Service | Direct URL | Nginx URL |
|---------|------------|-----------|
| Nginx   | http://localhost:80 | - |
| User    | http://localhost:8081 | http://localhost/user/ |
| Order   | http://localhost:8082 | http://localhost/order/ |
| Payment | http://localhost:8083 | http://localhost/payment/ |

## Testing API Endpoints

### Login

```bash
curl -X POST http://localhost/user/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' \
  -c /tmp/cookies.txt
```

### Get Protected Resource

```bash
curl http://localhost/user/users \
  -b /tmp/cookies.txt
```

### Create Order (Authenticated)

```bash
curl -X POST http://localhost/order/orders \
  -H "Content-Type: application/json" \
  -d '{"product":"Test Product","amount":99.99}' \
  -b /tmp/cookies.txt
```

### Health Check

```bash
curl http://localhost/health
```

## Default Credentials

| Username | Password |
|----------|----------|
| admin | admin123 |
| user | user123 |

## Environment Variables

### User Service
- `PORT`: Server port (default: 8081)
- `SERVICE_NAME`: Service identifier
- `JWT_SECRET`: Secret key for JWT signing

### Order Service
- `PORT`: Server port (default: 8082)
- `SERVICE_NAME`: Service identifier
- `JWT_SECRET`: Secret key for JWT signing

### Payment Service
- `PORT`: Server port (default: 8083)
- `SERVICE_NAME`: Service identifier
- `JWT_SECRET`: Secret key for JWT signing

## Features

### Caching
- User and Order services: 60-minute cache
- Payment service: No caching (sensitive data)
- Auth endpoints (login/register/logout): No caching

### Rate Limiting
- API endpoints: 10 requests/second
- Auth endpoints: 5 requests/second

### Security Headers
- X-Frame-Options
- X-Content-Type-Options
- X-XSS-Protection
- Referrer-Policy

### Connection Limits
- Maximum concurrent connections per IP: 50
- Maximum request body size: 10MB

## Troubleshooting

### Services Not Starting

```bash
docker compose logs nginx
docker compose logs user-service
```

### Port Already in Use

Check if port 80 is already in use:
```bash
lsof -i :80
```

### Cache Issues

Clear cache and rebuild:
```bash
make clean
make build
make up
```

### JWT Token Issues

If authentication fails, ensure:
1. Cookie is being stored correctly
2. Cookie is being sent with requests
3. JWT_SECRET matches across services

## Cleanup

```bash
make clean
```

This removes all containers, networks, and volumes.

