# Payment Service

The Payment Service is a Go/Gin-based microservice that handles payment processing.

## Overview

| Property | Value |
|----------|-------|
| Language | Go |
| Framework | Gin |
| Port | 8083 |
| Container Name | payment-service |
| Database | In-memory |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| PORT | Server port | 8083 |
| SERVICE_NAME | Service identifier | payment |
| JWT_SECRET | Secret key for JWT signing | (from environment) |

## API Endpoints

All payment endpoints require a valid JWT token in the `token` cookie.

### POST /payments
Create a new payment.

**Request:**
```json
{
  "order_id": 1,
  "amount": 100.00,
  "method": "credit_card"
}
```

**Response:**
```json
{
  "message": "Payment created successfully",
  "payment": {
    "id": 1,
    "user_id": 1,
    "order_id": 1,
    "amount": 100.00,
    "method": "credit_card",
    "status": "pending",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### GET /payments
Get all payments for the authenticated user.

**Response:**
```json
{
  "payments": [
    {
      "id": 1,
      "user_id": 1,
      "order_id": 1,
      "amount": 100.00,
      "method": "credit_card",
      "status": "completed",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

### GET /payments/:id
Get payment by ID (only if owned by authenticated user).

**Response:**
```json
{
  "payment": {
    "id": 1,
    "user_id": 1,
    "order_id": 1,
    "amount": 100.00,
    "method": "credit_card",
    "status": "completed",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### PUT /payments/:id
Update a payment (only if owned by authenticated user).

**Request:**
```json
{
  "method": "paypal",
  "status": "completed"
}
```

**Response:**
```json
{
  "message": "Payment updated successfully",
  "payment": {}
}
```

### DELETE /payments/:id
Delete a payment (only if owned by authenticated user).

**Response:**
```json
{
  "message": "Payment deleted successfully"
}
```

### Health Check

#### GET /health
Health check endpoint.

**Response:**
```json
{
  "status": "ok",
  "service": "payment"
}
```

## Default Payments

| ID | User ID | Order ID | Amount | Method | Status |
|----|---------|----------|--------|--------|--------|
| 1 | 1 | 1 | 100.00 | credit_card | completed |
| 2 | 1 | 2 | 200.00 | paypal | completed |
| 3 | 2 | 3 | 150.00 | credit_card | pending |

## Nginx Routing

The Payment Service is accessible through Nginx at:
- `/payment/` - Base path
- `/api/payment/` - Alternative API path

## Security

**No Caching**: Payment service responses are NOT cached due to the sensitive nature of payment data. All requests bypass the cache to ensure security and data freshness.

