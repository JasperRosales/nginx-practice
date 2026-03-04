# Order Service

The Order Service is a Go/Gin-based microservice that handles order management.

## Overview

| Property | Value |
|----------|-------|
| Language | Go |
| Framework | Gin |
| Port | 8082 |
| Container Name | order-service |
| Database | In-memory |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| PORT | Server port | 8082 |
| SERVICE_NAME | Service identifier | order |
| JWT_SECRET | Secret key for JWT signing | (from environment) |

## API Endpoints

All order endpoints require a valid JWT token in the `token` cookie.

### POST /orders
Create a new order.

**Request:**
```json
{
  "product": "string",
  "amount": 100.00
}
```

**Response:**
```json
{
  "message": "Order created successfully",
  "order": {
    "id": 1,
    "user_id": 1,
    "product": "string",
    "amount": 100.00,
    "status": "pending",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### GET /orders
Get all orders for the authenticated user.

**Response:**
```json
{
  "orders": [
    {
      "id": 1,
      "user_id": 1,
      "product": "string",
      "amount": 100.00,
      "status": "pending",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

### GET /orders/:id
Get order by ID (only if owned by authenticated user).

**Response:**
```json
{
  "order": {
    "id": 1,
    "user_id": 1,
    "product": "string",
    "amount": 100.00,
    "status": "pending",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### PUT /orders/:id
Update an order (only if owned by authenticated user).

**Request:**
```json
{
  "product": "string",
  "amount": 150.00,
  "status": "completed"
}
```

**Response:**
```json
{
  "message": "Order updated successfully",
  "order": {}
}
```

### DELETE /orders/:id
Delete an order (only if owned by authenticated user).

**Response:**
```json
{
  "message": "Order deleted successfully"
}
```

### Health Check

#### GET /health
Health check endpoint.

**Response:**
```json
{
  "status": "ok",
  "service": "order"
}
```

## Default Orders

| ID | User ID | Product | Amount | Status |
|----|---------|---------|--------|--------|
| 1 | 1 | Product A | 100.00 | pending |
| 2 | 1 | Product B | 200.00 | completed |
| 3 | 2 | Product C | 150.00 | pending |

## Nginx Routing

The Order Service is accessible through Nginx at:
- `/order/` - Base path
- `/api/order/` - Alternative API path

### Caching

Order service responses are cached for 60 minutes.

