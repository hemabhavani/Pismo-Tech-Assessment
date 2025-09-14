# Pismo Assignment - Account & Transaction Management API

A RESTful API for managing customer accounts and transactions, built with Go and PostgreSQL.

## Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Requirements](#requirements)
- [Installation](#installation)
- [Running the Application](#running-the-application)
- [API Documentation](#api-documentation)
- [Testing](#testing)
- [Database Schema](#database-schema)
- [Environment Variables](#environment-variables)
- [Docker Setup](#docker-setup)
- [API Endpoints](#api-endpoints)

## Architecture

The application follows a clean architecture pattern with the following layers:

```
cmd/
├── main.go                 # Application entry point
internal/
├── models/                 # Data models and business entities
├── repository/             # Data access layer
├── service/                # Business logic layer
├── handler/                # HTTP handlers (presentation layer)
├── router/                 # Route definitions and setup
│   ├── router.go           # Main router setup
│   └── routes.go           # Route definitions
└── database/               # Database connection and migrations
tests/                      # Unit tests
migrations/                 # Database migrations
docs/                       # Swagger documentation
```

## Requirements

- Go 1.23+
- PostgreSQL 12+
- Docker

## Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd Pismo-Tech-Assessment
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up PostgreSQL database**
   - Create a PostgreSQL database named `pismo`
   - Update database connection settings in environment variables

## Running the Application

### Available Make Commands

For convenience, you can use the included Makefile:

```bash
#Start with Docker
make start

# Run tests
make test

# Clean up Docker containers
make stop
```

### Docker Deployment

1. **Build and run with Docker Compose**
   ```bash
   # Option 1: Direct Docker Compose command
   docker-compose up --build
   
   # Option 2: Using Makefile (easier)
   make start
   ```

2. **The application will be available at:**
   - API: `http://localhost:8080`
   - Swagger UI: `http://localhost:8080/swagger/index.html`
   - Health Check: `http://localhost:8080/health`

## API Documentation

The API documentation is available through Swagger UI at `/swagger/index.html` when the application is running.

### Generating Swagger Documentation

If you need to regenerate the Swagger documentation:

```bash
# Install swag CLI tool
go install github.com/swaggo/swag/cmd/swag@latest

# Generate docs
swag init -g cmd/main.go -o docs/
```

## Testing

### Running Tests

```bash
# Run all tests
go test ./tests/...

# Run tests with coverage
go test ./tests/... -cover

# Run tests with verbose output
go test ./tests/... -v
```

### Test Coverage

The application includes comprehensive unit tests covering:
- Service layer business logic
- Model functions and validations

## Database Schema

The application uses PostgreSQL with the following tables:

### Accounts
- `account_id` (Primary Key)
- `document_number` (Unique)
- `created_at`
- `updated_at`

### Operation Types
- `operation_type_id` (Primary Key)
- `description`
- `created_at`
- `updated_at`

### Transactions
- `transaction_id` (Primary Key)
- `account_id` (Foreign Key)
- `operation_type_id` (Foreign Key)
- `amount`
- `event_date`
- `created_at`
- `updated_at`

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `pismo` |
| `PORT` | Application port | `8080` |

## Docker Setup

The application includes Docker support with:

- **Multi-stage Dockerfile**: Optimized for production
- **Docker Compose**: Includes PostgreSQL database
- **Health checks**: Ensures database is ready before starting the application
- **Persistent volumes**: Database data persists between container restarts

## API Endpoints

### Accounts

#### Create Account
```http
POST /api/v1/accounts
Content-Type: application/json

{
  "document_number": "1234"
}
```

#### Get Account
```http
GET /api/v1/accounts/{accountId}
```


### Transactions

#### Create Transaction
```http
POST /api/v1/transactions
Content-Type: application/json

{
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45
}
```



### Operation Types

The system supports the following operation types:

1. **Purchase** (ID: 1) - Stored as negative amount
2. **Installment Purchase** (ID: 2) - Stored as negative amount
3. **Withdrawal** (ID: 3) - Stored as negative amount
4. **Payment** (ID: 4) - Stored as positive amount

### Example Requests

#### Create Account
```bash
curl -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number": "12345678900"}'
```

#### Create Transaction
```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id": 1, "operation_type_id": 4, "amount": 123.45}'
```

#### Get Account
```bash
curl http://localhost:8080/api/v1/accounts/1
```

## Health Check

The application provides a health check endpoint:

```http
GET /health
```

Response:
```json
{
  "status": "healthy"
}
```

## Business Rules

1. **Document Number Uniqueness**: Each account must have a unique document number
2. **Amount Processing**: 
   - Purchase, Installment Purchase, Withdrawal → Negative amounts (debits)
   - Payment → Positive amounts (credits)
3. **Validation**: All requests are validated before processing
4. **Foreign Key Constraints**: Transactions must reference existing accounts and operation types

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK`: Successful GET requests
- `201 Created`: Successful POST requests
- `400 Bad Request`: Invalid request data
- `404 Not Found`: Resource not found
- `500 Internal Server Error`: Server errors

Error responses include descriptive messages:
```json
{
  "error": "Account with document number 1234 already exists"
}
```
