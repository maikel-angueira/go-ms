# Go Microservices Project

A Go workspace with multiple microservices following **Hexagonal Architecture (Ports & Adapters)**, **Domain-Driven Design (DDD)**, and **Vertical Slice Architecture**.

## Project Structure

```
go-ms/
├── go.work                                    # Go workspace file
├── README.md                                  # This file
│
├── plans/                                     # Architecture documentation
│   └── architecture-plan.md
│
├── shared/                                    # Shared modules (reusable across services)
│   ├── utils/                                 # Utilities: logger, response, pagination, validation
│   ├── features/                              # Shared features: health check, middleware
│   └── security/                              # Security: JWT, hashing, auth middleware
│
└── services/                                  # Microservices
    ├── notification-ms/                       # Notification service (REST API)
    └── hr-ms/                                 # HR service (placeholder)
```

## Architecture

### Hexagonal Architecture (Ports & Adapters)

The project follows **Hexagonal Architecture** where:

- **Core** (`core/`): Contains domain entities, value objects, events, and port interfaces. Zero external dependencies.
- **Application** (`application/`): Vertical slices implementing inbound ports (use cases).
- **Driving Adapters** (`adapter/driving/`): Primary adapters like HTTP handlers that call inbound ports.
- **Driven Adapters** (`adapter/driven/`): Secondary adapters like database repositories that implement outbound ports.

```
┌─────────────────────────────────────────────────────────┐
│                    Driving Adapters                      │
│              (HTTP Router, GIN Handlers)                 │
├─────────────────────────────────────────────────────────┤
│                      Inbound Ports                       │
│         (CreateNotificationPort, GetNotificationPort)    │
├─────────────────────────────────────────────────────────┤
│                   Application Layer                      │
│              (Vertical Slice Handlers)                   │
├─────────────────────────────────────────────────────────┤
│                     Outbound Ports                       │
│              (NotificationRepository)                    │
├─────────────────────────────────────────────────────────┤
│                    Driven Adapters                       │
│            (GORM Repository, PostgreSQL)                 │
└─────────────────────────────────────────────────────────┘
```

## Modules

### Shared Modules

| Module | Path | Description |
|--------|------|-------------|
| `utils` | `shared/utils/` | Logger, HTTP response helpers, pagination, validation |
| `features` | `shared/features/` | Health check handler, GIN middleware (CORS, logging, recovery) |
| `security` | `shared/security/` | JWT tokens, password hashing, auth middleware |

### Services

#### notification-ms

REST API for managing notifications using GIN and GORM with PostgreSQL.

**Endpoints:**

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| POST | `/api/v1/notifications` | Create notification |
| GET | `/api/v1/notifications/:id` | Get notification by ID |
| GET | `/api/v1/notifications` | List notifications (with filters) |
| PUT | `/api/v1/notifications/:id` | Update notification |
| DELETE | `/api/v1/notifications/:id` | Delete notification |

## Quick Start

### Prerequisites

- Go 1.24+
- Docker & Docker Compose
- PostgreSQL (if running locally)

### Running with Docker Compose

```bash
cd services/notification-ms
docker-compose up -d
```

This will start:
- PostgreSQL on port 5432
- notification-ms on port 8080

### Running Locally

1. Start PostgreSQL:
```bash
docker run -d \
  --name postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=notification_ms \
  -p 5432:5432 \
  postgres:16-alpine
```

2. Run the service:
```bash
cd services/notification-ms
go run cmd/api/main.go
```

### Testing the API

Create a notification:
```bash
curl -X POST http://localhost:8080/api/v1/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Welcome",
    "message": "Welcome to the system!",
    "type": "email",
    "recipient_id": "user-123"
  }'
```

List notifications:
```bash
curl http://localhost:8080/api/v1/notifications
```

Get notification by ID:
```bash
curl http://localhost:8080/api/v1/notifications/{id}
```

Health check:
```bash
curl http://localhost:8080/health
```

## Technology Stack

| Component | Technology |
|-----------|-----------|
| Language | Go 1.24 |
| HTTP Framework | GIN |
| ORM | GORM |
| Database | PostgreSQL |
| Logging | slog |
| Config | Viper |
| Validation | go-playground/validator |
| JWT | golang-jwt/jwt/v5 |
| Containerization | Docker + Docker Compose |

## Design Patterns

- **Hexagonal Architecture**: Ports and adapters for dependency inversion
- **Domain-Driven Design (DDD)**: Entities, value objects, repository interfaces
- **Vertical Slice Architecture**: Each use case is self-contained
- **Repository Pattern**: Abstract data access
- **Dependency Injection**: Constructor-based DI in composition root

## Environment Variables

For `notification-ms`:

| Variable | Default | Description |
|----------|---------|-------------|
| `NOTIFICATION_SERVER_PORT` | 8080 | HTTP server port |
| `NOTIFICATION_DATABASE_HOST` | localhost | PostgreSQL host |
| `NOTIFICATION_DATABASE_PORT` | 5432 | PostgreSQL port |
| `NOTIFICATION_DATABASE_USER` | postgres | PostgreSQL user |
| `NOTIFICATION_DATABASE_PASSWORD` | postgres | PostgreSQL password |
| `NOTIFICATION_DATABASE_DATABASE` | notification_ms | Database name |
| `NOTIFICATION_LOG_LEVEL` | info | Log level (debug, info, warn, error) |
| `NOTIFICATION_LOG_FORMAT` | json | Log format (json, text) |

## Adding a New Microservice

1. Create a new directory under `services/`
2. Initialize Go module:
   ```bash
   cd services/new-ms
   go mod init github.com/maikel.angueira/go-ms/services/new-ms
   ```
3. Add the service to `go.work`
4. Follow the same hexagonal architecture structure
5. Import shared modules as needed:
   ```go
   import "github.com/maikel.angueira/go-ms/shared/utils"
   ```

## License

MIT