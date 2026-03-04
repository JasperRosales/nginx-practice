# Make Commands

This document describes all available Make commands for managing the Docker-based microservices application.

## Available Commands

### Build Commands

| Command | Description |
|---------|-------------|
| `make build` | Build all Docker services |
| `make rebuild-nginx` | Rebuild only the Nginx container |

### Service Commands

| Command | Description |
|---------|-------------|
| `make up` | Start all services in detached mode |
| `make down` | Stop all services |
| `make restart` | Restart all services |
| `make clean` | Stop services and remove volumes |

### Logging Commands

| Command | Description |
|---------|-------------|
| `make logs` | View logs for all services (follow mode) |
| `make logs-gateway` | View logs for gateway service |
| `make logs-nginx` | View logs for Nginx service |

### Testing Commands

| Command | Description |
|---------|-------------|
| `make ping` | Quick health check for Nginx |
| `make health` | Check health of all services |
| `make test-auth` | Test authentication flow |
| `make test-cache` | Test caching functionality |

### Git Commands

| Command | Description |
|---------|-------------|
| `make push m="commit message"` | Add, commit, and push changes |

## Usage Examples

```bash
# Start the application
make up

# Check health
make health

# Test authentication
make test-auth

# View logs
make logs

# Stop and clean up
make clean
```

## Notes

- All services must be running before executing test commands
- The `make push` command requires a commit message parameter
- Health checks require services to be fully started

