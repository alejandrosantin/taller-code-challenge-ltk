# Events API - Go Backend Challenge

A RESTful API service for managing events built with Go and PostgreSQL.

## Prerequisites

- Go 1.22+
- PostgreSQL 14+

## Quick Start

### 1. Database Setup

```bash
# Create database
createdb events_db

# Run schema
psql -d events_db -f schema.sql
```

### 2. Environment Variables (optional)

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=events_db
export DB_SSLMODE=disable
export PORT=8080
```

### 3. Run the Service

```bash
go mod tidy
go run api/main.go
```

## API Endpoints

### Create Event
```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Team Meeting",
    "description": "Weekly sync",
    "start_time": "2025-01-15T10:00:00Z",
    "end_time": "2025-01-15T11:00:00Z"
  }'
```

### List Events
```bash
curl http://localhost:8080/events
```

### Get Event by ID
```bash
curl http://localhost:8080/events/{uuid}
```

## Project Structure

```
├── api/
│   └── main.go              # Entry point, DI, routing
├── business/
│   ├── domain/              # Domain models and validation
│   ├── repository/          # Repository interfaces
│   └── usecase/             # Business logic
├── infrastructure/
│   ├── database/            # PostgreSQL implementation
│   └── handlers/            # HTTP handlers
├── schema.sql               # Database schema
└── go.mod
```

## Running Tests

```bash
go test ./...
```

## Architecture

Clean Architecture with layers:
- **Domain**: Core entities and validation rules
- **Usecase**: Business logic orchestration
- **Repository**: Data access abstraction
- **Handlers**: HTTP request/response handling
