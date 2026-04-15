# Go Microservices Project — Architecture Plan

## Overview

A Go workspace with multiple microservices and shared modules. The first microservice (`notification-ms`) implements REST APIs using **GIN** (HTTP) and **GORM** (ORM) with **PostgreSQL**, following a combination of **DDD**, **Vertical Slice**, and **Hexagonal Architecture** (Ports & Adapters) patterns.

---

## Module Path

`github.com/maikel.angueira/go-ms`

---

## High-Level Architecture

```mermaid
graph TD
    subgraph Workspace
        subgraph Shared
            Utils[shared/utils]
            Features[shared/features]
            Security[shared/security]
        end
        subgraph Services
            NotifMS[services/notification-ms]
            HRMS[services/hr-ms - future]
        end
        NotifMS --> Utils
        NotifMS --> Features
        NotifMS --> Security
        HRMS -.-> Utils
        HRMS -.-> Features
        HRMS -.-> Security
    end
```

---

## Hexagonal Architecture — Ports & Adapters

```mermaid
graph LR
    subgraph Driving Adapters - Primary
        GIN[GIN HTTP Handler]
        Health[Health Check]
    end

    subgraph Core
        Ports[Ports - Interfaces]
        Domain[Domain - Entities VOs Events]
        App[Application - Vertical Slices]
    end

    subgraph Driven Adapters - Secondary
        GORM[GORM Repository]
        PG[PostgreSQL]
    end

    GIN --> Ports
    Health --> Ports
    Ports --> App
    App --> Domain
    App --> Ports
    Ports --> GORM
    GORM --> PG
```

### Core Principles

1. **Domain is king** — The center of the hexagon. Pure Go, zero external dependencies. Entities, value objects, domain events, and domain errors live here.
2. **Ports are contracts** — Interfaces defined by the core. **Inbound ports** (use case interfaces) define what the application can do. **Outbound ports** (repository interfaces) define what the application needs from external systems.
3. **Adapters plug into ports** — **Driving adapters** (GIN handlers) call inbound ports. **Driven adapters** (GORM repositories) implement outbound ports.
4. **Dependency rule** — Dependencies always point inward. Adapters depend on ports. Ports depend on domain. Domain depends on nothing.

### Vertical Slices in the Application Layer

Each use case is a self-contained vertical slice that implements an inbound port:

```mermaid
graph TD
    subgraph Inbound Ports
        CreatePort[CreateNotificationPort]
        GetByIDPort[GetByIDPort]
        ListPort[ListNotificationsPort]
        UpdatePort[UpdateNotificationPort]
        DeletePort[DeleteNotificationPort]
    end

    subgraph Vertical Slices - Application
        CreateSlice[create/ handler + DTOs]
        GetByIDSlice[getbyid/ handler + DTOs]
        ListSlice[list/ handler + DTOs]
        UpdateSlice[update/ handler + DTOs]
        DeleteSlice[delete/ handler + DTOs]
    end

    subgraph Outbound Port
        RepoPort[NotificationRepository Port]
    end

    CreatePort -.-> CreateSlice
    GetByIDPort -.-> GetByIDSlice
    ListPort -.-> ListSlice
    UpdatePort -.-> UpdateSlice
    DeletePort -.-> DeleteSlice

    CreateSlice --> RepoPort
    GetByIDSlice --> RepoPort
    ListSlice --> RepoPort
    UpdateSlice --> RepoPort
    DeleteSlice --> RepoPort
```

---

## Project Structure

```
go-ms/
├── go.work                                        # Go workspace file
├── plans/                                         # Architecture plans
│
├── shared/
│   ├── utils/                                     # Shared utilities module
│   │   ├── go.mod
│   │   ├── logger/
│   │   │   └── logger.go                          # Structured logging wrapper
│   │   ├── response/
│   │   │   └── response.go                        # Standardized HTTP response helpers
│   │   ├── pagination/
│   │   │   └── pagination.go                      # Pagination utilities
│   │   └── validation/
│   │       └── validation.go                      # Validation helpers
│   │
│   ├── features/                                  # Shared features module
│   │   ├── go.mod
│   │   ├── health/
│   │   │   └── health.go                          # Health check handler
│   │   └── middleware/
│   │       ├── cors.go                            # CORS middleware
│   │       ├── logging.go                         # Request logging middleware
│   │       └── recovery.go                        # Panic recovery middleware
│   │
│   └── security/                                  # Shared security module
│       ├── go.mod
│       ├── jwt/
│       │   ├── token.go                           # JWT generation and validation
│       │   └── claims.go                          # JWT claims structure
│       ├── hashing/
│       │   └── hashing.go                         # Password hashing utilities
│       └── middleware/
│           └── auth_middleware.go                  # Auth middleware for GIN
│
├── services/
│   ├── notification-ms/                           # Notification microservice
│   │   ├── go.mod
│   │   ├── cmd/
│   │   │   └── api/
│   │   │       └── main.go                        # Application entry point - wires adapters
│   │   ├── config/
│   │   │   └── config.yaml                        # Configuration file
│   │   │
│   │   ├── core/                                  # HEXAGONAL CORE
│   │   │   ├── domain/                            # Domain - innermost, no dependencies
│   │   │   │   ├── entity/
│   │   │   │   │   └── notification.go            # Notification entity
│   │   │   │   ├── valueobject/
│   │   │   │   │   ├── notification_type.go       # Notification type VO
│   │   │   │   │   └── notification_status.go     # Notification status VO
│   │   │   │   ├── event/
│   │   │   │   │   └── notification_events.go     # Domain events
│   │   │   │   └── error/
│   │   │   │       └── errors.go                  # Domain-specific errors
│   │   │   │
│   │   │   └── port/                              # Ports - interfaces defined by core
│   │   │       ├── inbound/                       # Inbound ports - use case interfaces
│   │   │       │   ├── create_notification.go     # Create notification port
│   │   │       │   ├── get_notification.go        # Get notification port
│   │   │       │   ├── list_notifications.go      # List notifications port
│   │   │       │   ├── update_notification.go      # Update notification port
│   │   │       │   └── delete_notification.go     # Delete notification port
│   │   │       └── outbound/                      # Outbound ports - repository interfaces
│   │   │           └── notification_repository.go  # Repository port interface
│   │   │
│   │   ├── application/                          # APPLICATION - Vertical Slices
│   │   │   └── notification/
│   │   │       ├── create/
│   │   │       │   ├── handler.go                 # Implements CreateNotificationPort
│   │   │       │   ├── request.go                 # Create request DTO
│   │   │       │   └── response.go                # Create response DTO
│   │   │       ├── getbyid/
│   │   │       │   ├── handler.go                 # Implements GetNotificationPort
│   │   │       │   ├── request.go
│   │   │       │   └── response.go
│   │   │       ├── list/
│   │   │       │   ├── handler.go                 # Implements ListNotificationsPort
│   │   │       │   ├── request.go
│   │   │       │   └── response.go
│   │   │       ├── update/
│   │   │       │   ├── handler.go                 # Implements UpdateNotificationPort
│   │   │       │   ├── request.go
│   │   │       │   └── response.go
│   │   │       └── delete/
│   │   │           ├── handler.go                 # Implements DeleteNotificationPort
│   │   │           ├── request.go
│   │   │           └── response.go
│   │   │
│   │   └── adapter/                              # ADAPTERS - Primary & Secondary
│   │       ├── driving/                           # Driving adapters - inbound
│   │       │   └── http/
│   │       │       ├── router.go                  # GIN router setup
│   │       │       └── handler/
│   │       │           └── notification_handler.go # HTTP handler -> calls inbound ports
│   │       └── driven/                            # Driven adapters - outbound
│   │           ├── persistence/
│   │           │   ├── model/
│   │           │   │   └── notification_model.go  # GORM model
│   │           │   ├── mapper/
│   │           │   │   └── notification_mapper.go  # Domain <-> GORM mapping
│   │           │   └── repository/
│   │           │       └── notification_repository_impl.go # Implements outbound port
│   │           ├── config/
│   │           │   └── config.go                  # Configuration loader adapter
│   │           └── database/
│   │               └── postgres.go                # PostgreSQL connection adapter
│   │
│   └── hr-ms/                                    # HR microservice - future scaffold
│       ├── go.mod
│       └── cmd/
│           └── api/
│               └── main.go                        # Placeholder entry point
│
├── Dockerfile
├── docker-compose.yml
└── README.md
```

---

## Notification Domain Model

```mermaid
classDiagram
    class Notification {
        +UUID ID
        +string Title
        +string Message
        +NotificationType Type
        +NotificationStatus Status
        +string RecipientID
        +time CreatedAt
        +time UpdatedAt
    }
    
    class NotificationType {
        <<Value Object>>
        +string Value
        +Email
        +SMS
        +Push
        +InApp
    }
    
    class NotificationStatus {
        <<Value Object>>
        +string Value
        +Pending
        +Sent
        +Failed
        +Read
    }
    
    class NotificationRepository {
        <<Outbound Port Interface>>
        +Create ctx notification Notification
        +GetByID ctx id UUID Notification
        +List ctx filter ListFilter ListResult
        +Update ctx notification Notification
        +Delete ctx id UUID error
    }
    
    class CreateNotificationPort {
        <<Inbound Port Interface>>
        +Execute ctx request CreateRequest Notification
    }
    
    Notification --> NotificationType
    Notification --> NotificationStatus
    NotificationRepository ..> Notification
    CreateNotificationPort ..> Notification
```

---

## REST API Endpoints

| Method | Path | Description | Inbound Port | Driving Adapter |
|--------|------|-------------|--------------|-----------------|
| POST | `/api/v1/notifications` | Create a notification | `CreateNotificationPort` | `http/handler` |
| GET | `/api/v1/notifications/:id` | Get notification by ID | `GetNotificationPort` | `http/handler` |
| GET | `/api/v1/notifications` | List notifications | `ListNotificationsPort` | `http/handler` |
| PUT | `/api/v1/notifications/:id` | Update a notification | `UpdateNotificationPort` | `http/handler` |
| DELETE | `/api/v1/notifications/:id` | Delete a notification | `DeleteNotificationPort` | `http/handler` |
| GET | `/health` | Health check | — | shared/features/health |

---

## Dependency Flow & Wiring

```mermaid
graph TD
    Main[cmd/api/main.go] --> Config[adapter/driven/config]
    Main --> DB[adapter/driven/database]
    Main --> RepoImpl[adapter/driven/persistence/repository]
    Main --> AppHandlers[application/notification/*]
    Main --> Router[adapter/driving/http/router]
    
    Config --> DB
    DB --> RepoImpl
    RepoImpl --> OutboundPort[core/port/outbound]
    AppHandlers --> InboundPort[core/port/inbound]
    AppHandlers --> OutboundPort
    Router --> InboundPort

    style Main fill:#e74c3c,color:#fff
    style InboundPort fill:#2ecc71,color:#fff
    style OutboundPort fill:#2ecc71,color:#fff
```

The `main.go` is the **composition root** — it wires adapters to ports:

1. Load configuration via driven adapter
2. Connect to PostgreSQL via driven adapter
3. Create repository implementation — implements outbound port
4. Create application handlers — implement inbound ports, receive outbound port via constructor
5. Create GIN router — driving adapter receives inbound ports
6. Start server

---

## Go Workspace Configuration

The `go.work` file will link all modules:

```
go 1.24

use (
    ./shared/utils
    ./shared/features
    ./shared/security
    ./services/notification-ms
    ./services/hr-ms
)
```

Each module has its own `go.mod` with the module path pattern:
- `github.com/maikel.angueira/go-ms/shared/utils`
- `github.com/maikel.angueira/go-ms/shared/features`
- `github.com/maikel.angueira/go-ms/shared/security`
- `github.com/maikel.angueira/go-ms/services/notification-ms`
- `github.com/maikel.angueira/go-ms/services/hr-ms`

---

## Key Design Decisions

1. **Hexagonal Architecture** — Core domain and ports have zero external dependencies. All framework concerns live in adapters.
2. **Ports as contracts** — Inbound ports define what the app *can do*. Outbound ports define what the app *needs*. Both are interfaces in `core/port/`.
3. **Vertical Slices in Application Layer** — Each use case is isolated, easy to find, modify, and test independently. Each slice implements an inbound port.
4. **Driving vs Driven Adapters** — `adapter/driving/` handles inbound concerns (HTTP/GIN). `adapter/driven/` handles outbound concerns (GORM/PostgreSQL). Clear separation.
5. **GORM Model Mapping** — Separate GORM models from domain entities via mappers in `adapter/driven/persistence/mapper/`, keeping domain pure.
6. **Shared Modules** — Reusable across all microservices, each is an independent Go module.
7. **Constructor Injection** — Simple, explicit, no DI framework — idiomatic Go. Composition root in `main.go`.
8. **Value Objects for Type/Status** — Type-safe enums preventing invalid states at the domain level.
9. **Go Workspace** — Enables local development across modules without publishing to a registry.

---

## Technology Stack

| Component | Technology |
|-----------|-----------|
| Language | Go 1.24 |
| HTTP Framework | GIN |
| ORM | GORM |
| Database | PostgreSQL |
| JWT | golang-jwt/jwt/v5 |
| Logging | slog — structured logging |
| Config | Viper |
| Validation | go-playground/validator |
| UUID | google/uuid |
| Containerization | Docker + Docker Compose |