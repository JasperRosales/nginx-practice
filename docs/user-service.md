# User Service

The User Service is a Go/Gin-based microservice that handles user authentication and management.

## Overview

| Property | Value |
|----------|-------|
| Language | Go |
| Framework | Gin |
| Port | 8081 |
| Container Name | user-service |
| Database | In-memory |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| PORT | Server port | 8081 |
| SERVICE_NAME | Service identifier | user |
| JWT_SECRET | Secret key for JWT signing | (from environment) |

## API Endpoints

### Public Endpoints

#### POST /register
Register a new user.

**Request:**
```json
{
  "username": "string",
  "password": "string",
  "email": "string"
}
```

**Response:**
```json
{
  "message": "User registered successfully",
  "user_id": 1
}
```

#### POST /login
Authenticate user and receive JWT token.

**Request:**
```json
{
  "username": "string",
  "password": "string"
}
```

**Response:**
```json
{
  "message": "Login successful",
  "username": "string"
}
```

A JWT cookie named `token` is set with 24-hour expiry.

#### POST /logout
Clear authentication cookie.

**Response:**
```json
{
  "message": "Logout successful"
}
```

### Protected Endpoints

All protected endpoints require a valid JWT token in the `token` cookie.

#### GET /users
Get all users (passwords excluded).

**Response:**
```json
{
  "users": [
    {
      "id": 1,
      "username": "string",
      "email": "string"
    }
  ]
}
```

#### GET /users/:id
Get user by ID.

**Response:**
```json
{
  "id": 1,
  "username": "string",
  "email": "string"
}
```

#### PUT /users/:id
Update user information.

**Request:**
```json
{
  "email": "string",
  "password": "string"
}
```

**Response:**
```json
{
  "message": "User updated successfully",
  "user": {}
}
```

#### DELETE /users/:id
Delete a user.

**Response:**
```json
{
  "message": "User deleted successfully"
}
```

### Health Check

#### GET /health
Health check endpoint.

**Response:**
```json
{
  "status": "ok",
  "service": "user"
}
```

## Default Users

| Username | Password |
|----------|----------|
| admin | admin123 |
| user | user123 |

## Nginx Routing

The User Service is accessible through Nginx at:
- `/user/` - Base path
- `/api/user/` - Alternative API path

### Caching

User service responses are cached for 60 minutes (except auth endpoints: register, login, logout).

