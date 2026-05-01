I used this same prompt in chatgpt, which had context, and copilot which had NO context. This copilot what it created. Actually amazing.
"design a Go service that would be used by Telesat's "Station and control" application team"

chatgpt: 
What the service does
Ingest telemetry from ground stations (status, metrics, events)
Accept control commands (e.g., schedule contact, change config)
Process asynchronously (validation, routing, retries)
Store + expose data for operators and other services

Stations / Devices
        ↓ (MQTT/HTTP)
     Ingestion (Go)
        ↓
   Message Queue (Kafka/NATS)
        ↓
  Workers (Go goroutines)
        ↓
 Storage (Time-series + SQL)
        ↓
   API (HTTP/JSON + gRPC)
        ↓
 Station & Control UI / other services


Worker pool (concurrency)

this is co-pilot's documentation: amazing too.
# Station Control Service

A Go-based microservice for managing and controlling satellite ground stations for Telesat's Station and Control application team.

## Overview

This service provides RESTful APIs for:
- Managing satellite ground stations (CRUD operations)
- Sending commands to stations (pointing, transmission, etc.)
- Monitoring station status and command execution
- User authentication and authorization

## Architecture

The service follows a clean architecture pattern with the following layers:
- **Handlers**: HTTP request/response handling
- **Services**: Business logic
- **Models**: Data structures and database models
- **Auth**: Authentication and authorization
- **Config**: Configuration management

## Technology Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Database**: PostgreSQL with GORM ORM
- **Authentication**: JWT tokens
- **Logging**: Logrus with JSON formatting

## API Endpoints

### Authentication
- `POST /api/v1/auth/login` - User login

### Stations
- `GET /api/v1/stations` - List all stations
- `POST /api/v1/stations` - Create a new station
- `GET /api/v1/stations/:id` - Get station details
- `PUT /api/v1/stations/:id` - Update station
- `DELETE /api/v1/stations/:id` - Delete station
- `POST /api/v1/stations/:id/commands` - Send command to station

### Commands
- `GET /api/v1/commands` - List all commands
- `GET /api/v1/commands/:id` - Get command details

## Configuration

Set the following environment variables:

- `DATABASE_URL`: PostgreSQL connection string
- `JWT_SECRET`: Secret key for JWT token signing
- `PORT`: Server port (default: 8080)

## Running the Service

1. Install dependencies:
   ```bash
   go mod download
   ```

2. Set up PostgreSQL database and update `DATABASE_URL`

3. Run the service:
   ```bash
   go run main.go
   ```

## Development

### Project Structure
```
station-control/
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── internal/
│   ├── auth/               # Authentication and authorization
│   ├── config/             # Configuration management
│   ├── handlers/           # HTTP handlers
│   ├── models/             # Data models
│   └── services/           # Business logic services
└── README.md               # This file
```

### Adding New Features

1. Define models in `internal/models/`
2. Implement business logic in `internal/services/`
3. Create HTTP handlers in `internal/handlers/`
4. Add routes in `main.go`

## Security

- JWT-based authentication
- Password hashing with bcrypt
- Role-based access control (admin, operator, user)
- Telemetry ingestion and status updates for ground stations
- Command queue processing for event-driven execution

## Monitoring

- Structured JSON logging
- Request/response logging via Gin middleware
- Database connection pooling

## Future Enhancements

- Real-time WebSocket connections for station status updates
- Command queue processing with distributed workers
- Integration with satellite telemetry systems
- API rate limiting
- Comprehensive testing suite