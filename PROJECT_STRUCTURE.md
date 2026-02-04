# Project Structure

This document outlines the complete project structure for the microservices platform.

## Root Structure

```
.
├── auth-service/              # ✅ Fully implemented
│   ├── cmd/                   # (Optional - for CLI commands)
│   ├── internal/
│   │   ├── handler/           # HTTP handlers
│   │   ├── service/           # Business logic
│   │   ├── repository/        # Data access layer
│   │   ├── model/             # Domain models
│   │   └── dto/               # Data transfer objects
│   ├── config/                # Configuration management
│   ├── routes/                # Route definitions
│   ├── migrations/            # Database migrations
│   ├── main.go                # Entry point
│   └── Dockerfile             # Container definition
│
├── tenant-service/            # 🔨 Skeleton (ready for implementation)
│   ├── config/
│   ├── routes/
│   ├── main.go
│   └── Dockerfile
│   # TODO: Add internal/ structure when implementing
│
├── catalog-service/           # 🔨 Skeleton
├── booking-service/           # 🔨 Skeleton
├── queue-service/            # 🔨 Skeleton
├── payment-service/           # 🔨 Skeleton
│
├── kong/                      # Kong API Gateway configuration
│   └── kong.yml               # Declarative configuration
│
├── docker-compose.yml         # Orchestration file
├── go.mod                     # Go module definition
├── go.sum                     # Go dependencies checksum (auto-generated)
├── env.example                # Environment variables template
├── .gitignore                 # Git ignore rules
├── README.md                  # Main documentation
└── PROJECT_STRUCTURE.md       # This file
```

## Service Structure (Clean Architecture)

Each service follows this structure:

```
service-name/
├── cmd/                       # Optional: CLI commands, tools
├── internal/                  # Private application code
│   ├── handler/               # HTTP request/response handling
│   │   └── [service]_handler.go
│   ├── service/               # Business logic layer
│   │   └── [service]_service.go
│   ├── repository/            # Data access layer
│   │   ├── db.go              # Database connection
│   │   └── [entity]_repository.go
│   ├── model/                 # Domain models
│   │   └── [entity].go
│   └── dto/                   # Data transfer objects
│       └── [entity]_dto.go
├── config/                    # Configuration
│   └── config.go
├── routes/                     # Route setup
│   └── routes.go
├── migrations/                 # Database migrations (if using SQL)
│   └── *.sql
├── main.go                     # Application entry point
└── Dockerfile                  # Container definition
```

## Implementation Status

| Service | Status | Database | Port |
|---------|--------|----------|------|
| auth-service | ✅ Complete | PostgreSQL | 8081 |
| tenant-service | 🔨 Skeleton | PostgreSQL | 8082 |
| catalog-service | 🔨 Skeleton | PostgreSQL | 8083 |
| booking-service | 🔨 Skeleton | PostgreSQL | 8084 |
| queue-service | 🔨 Skeleton | MongoDB | 8085 |
| payment-service | 🔨 Skeleton | PostgreSQL | 8086 |

## Next Steps for Skeleton Services

To implement a skeleton service, follow the `auth-service` pattern:

1. Create `internal/` directory structure
2. Implement models in `internal/model/`
3. Create DTOs in `internal/dto/`
4. Implement repository in `internal/repository/`
5. Implement business logic in `internal/service/`
6. Create handlers in `internal/handler/`
7. Update routes in `routes/routes.go`
8. Add database migrations if needed

## Key Principles

- **No shared models**: Each service has its own models
- **No direct DB access from handlers**: All DB access goes through repository
- **Business logic in service layer**: Handlers only handle HTTP
- **Context propagation**: Use `context.Context` everywhere
- **Environment-based config**: All configuration from environment variables
