# Nginx Configuration

The Nginx service acts as a reverse proxy, load balancer, and caching layer for the microservices architecture.

## Overview

| Property | Value |
|----------|-------|
| Container | nginx |
| Port | 80 |
| Cache Volume | nginx_cache |

## Configuration Sections

### Events Block

```nginx
events {
    worker_connections 1024;
    use epoll;
    multi_accept on;
}
```

- **worker_connections**: Maximum simultaneous connections per worker
- **use epoll**: Linux-specific optimized event model
- **multi_accept**: Accept multiple connections at once

### HTTP Block

#### Logging

```nginx
log_format main '$remote_addr - $remote_user [$time_local] "$request" '
                '$status $body_bytes_sent "$http_referer" '
                '"$http_user_agent" "$http_x_forwarded_for" '
                'rt=$request_time uct="$upstream_connect_time" '
                'uht="$upstream_header_time" urt="$upstream_response_time"';

access_log /var/log/nginx/access.log main;
error_log /var/log/nginx/error.log warn;
```

Extended logging format with timing metrics for performance monitoring.

#### Performance Settings

```nginx
sendfile on;
tcp_nopush on;
tcp_nodelay on;
keepalive_timeout 65;
types_hash_max_size 2048;
client_max_body_size 10M;
```

- **sendfile**: Efficient file serving
- **tcp_nopush**: Optimize TCP packet transmission
- **tcp_nodelay**: Reduce latency for keep-alive connections
- **keepalive_timeout**: Keep connections open
- **client_max_body_size**: Maximum request body size (10MB)

#### Gzip Compression

```nginx
gzip on;
gzip_vary on;
gzip_proxied any;
gzip_comp_level 6;
gzip_min_length 256;
gzip_types text/plain text/css text/xml application/json application/javascript 
           application/xml application/xml+rss text/javascript application/x-javascript;
```

Compresses responses to reduce bandwidth usage.

## Rate Limiting

### Request Rate Limiting

```nginx
limit_req_zone $binary_remote_addr zone=api_limit:10m rate=10r/s;
limit_req_zone $binary_remote_addr zone=auth_limit:10m rate=5r/s;
```

- **api_limit**: 10 requests per second for general API
- **auth_limit**: 5 requests per second for authentication endpoints
- **Shared memory**: 10MB for storing request records

### Connection Limiting

```nginx
limit_conn_zone $binary_remote_addr zone=conn_limit:10m;
```

Limits concurrent connections per IP address.

## Proxy Caching

```nginx
proxy_cache_path /var/cache/nginx levels=1:2 keys_zone=api_cache:50m 
                 max_size=500m inactive=60m use_temp_path=off;
```

- **keys_zone**: 50MB in-memory cache for keys
- **max_size**: 500MB maximum cache size on disk
- **inactive**: Remove entries after 60 minutes of inactivity
- **levels**: Directory structure for cache storage

## Upstream Services

### User Service
```nginx
upstream user_service {
    least_conn;
    server user:8081;
    keepalive 32;
}
```

### Order Service
```nginx
upstream order_service {
    least_conn;
    server order:8082;
    keepalive 32;
}
```

### Payment Service
```nginx
upstream payment_service {
    least_conn;
    server payment:8083;
    keepalive 32;
}
```

- **least_conn**: Load balancing algorithm
- **keepalive**: Keep connections open to upstream

## Server Configuration

### Security Headers

```nginx
add_header X-Frame-Options "SAMEORIGIN" always;
add_header X-Content-Type-Options "nosniff" always;
add_header X-XSS-Protection "1; mode=block" always;
add_header Referrer-Policy "strict-origin-when-cross-origin" always;
```

### Location Routes

| Path | Service | Caching |
|------|---------|---------|
| `/user/` | User Service | Yes (60m) |
| `/order/` | Order Service | Yes (60m) |
| `/payment/` | Payment Service | No |
| `/api/user/` | User Service | Yes (60m) |
| `/api/order/` | Order Service | Yes (60m) |
| `/api/payment/` | Payment Service | No |
| `/health` | Nginx | No |

### Cache Bypass

Auth endpoints bypass cache:
```nginx
map $request_uri $no_cache_auth {
    default 0;
    ~^/(user|api/user)/(register|login|logout) 1;
}
```

### Proxy Settings

```nginx
proxy_pass http://user_service/;
proxy_http_version 1.1;
proxy_set_header Host $host;
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
proxy_set_header Cookie $http_cookie;
```

## Cache Status Headers

All cached responses include `X-Cache-Status` header:
- **MISS**: Response was not in cache
- **HIT**: Response served from cache
- **BYPASS**: Cache bypassed
- **EXPIRED**: Cache entry expired
- **STALE**: Served stale cache while updating

