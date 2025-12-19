# User Management API

A complete RESTful API for managing users with dynamic age calculation, built with Go, Fiber, PostgreSQL, and SQLC.

## Features

- **RESTful API** with GoFiber framework
- **Type-safe database access** using SQLC
- **Dynamic age calculation** from date of birth (age never stored in database)
- **Structured logging** with Uber Zap
- **Request validation** with go-playground/validator
- **Clean architecture** (handlers → services → repositories)
- **Request tracking** with unique request IDs
- **Docker support** for easy deployment
- **Production-ready** with error handling and graceful shutdown

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go           # Application entry point
├── config/
│   └── config.go             # Configuration management
├── db/
│   ├── migrations/           # SQL migration files
│   ├── queries/              # SQLC query definitions
│   └── sqlc/                 # Generated SQLC code
├── internal/
│   ├── handler/              # HTTP handlers
│   ├── middleware/           # Custom middleware
│   ├── models/               # Data models and DTOs
│   ├── repository/           # Data access layer
│   ├── routes/               # Route definitions
│   ├── service/              # Business logic layer
│   └── logger/               # Logging setup
├── docker-compose.yml        # Docker orchestration
├── Dockerfile                # Container definition
├── Makefile                  # Build and development commands
└── sqlc.yaml                 # SQLC configuration
```

## Tech Stack

- **Go 1.21+**
- **GoFiber** - Fast HTTP framework
- **PostgreSQL** - Relational database
- **SQLC** - Type-safe SQL queries
- **Uber Zap** - Structured logging
- **go-playground/validator** - Input validation
- **Docker & Docker Compose** - Containerization

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 15+ (or use Docker)
- SQLC (for generating database code)

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd user-management-api
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Install SQLC (if not already installed)**
   ```bash
   make install-sqlc
   ```

4. **Generate SQLC code**
   ```bash
   make sqlc
   ```

### Running with Docker (Recommended)

1. **Start all services**
   ```bash
   make docker-up
   ```

   This will start:
   - PostgreSQL database on port 5432
   - API server on port 3000

2. **View logs**
   ```bash
   make docker-logs
   ```

3. **Stop services**
   ```bash
   make docker-down
   ```

### Running Locally

1. **Setup environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your database credentials
   ```

2. **Create database**
   ```bash
   createdb usermanagement
   ```

3. **Run migrations**
   ```bash
   make migrate-up
   ```

4. **Start the server**
   ```bash
   make run
   ```

The API will be available at `http://localhost:3000`

## API Endpoints

### Health Check
```bash
GET /health
```

### Create User
```bash
POST /api/v1/users
Content-Type: application/json

{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID
```bash
GET /api/v1/users/:id
```

Response includes dynamically calculated age:
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 34
}
```

### List All Users
```bash
GET /api/v1/users
```

### Update User
```bash
PUT /api/v1/users/:id
Content-Type: application/json

{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User
```bash
DELETE /api/v1/users/:id
```

## Testing with cURL

```bash
# Create a user
curl -X POST http://localhost:3000/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","dob":"1995-03-15"}'

# Get all users
curl http://localhost:3000/api/v1/users

# Get specific user
curl http://localhost:3000/api/v1/users/1

# Update user
curl -X PUT http://localhost:3000/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"John Updated","dob":"1995-03-15"}'

# Delete user
curl -X DELETE http://localhost:3000/api/v1/users/1
```

## Age Calculation Logic

The age is calculated dynamically at read time using the `calculateAge` function in the service layer:

```go
func calculateAge(dob time.Time) int {
    now := time.Now()
    age := now.Year() - dob.Year()
    
    // If birthday hasn't occurred this year yet, subtract one
    if now.Month() < dob.Month() || 
       (now.Month() == dob.Month() && now.Day() < dob.Day()) {
        age--
    }
    
    return age
}
```

This ensures the age is always accurate and handles leap years correctly.

## Validation Rules

- **name**: Required, non-empty string
- **dob**: Required, valid date in format YYYY-MM-DD, cannot be in the future

## Logging

All requests are logged with:
- Unique request ID (in X-Request-ID header)
- Request method and path
- Response status code
- Request duration
- Error details (when applicable)

## Error Handling

The API returns appropriate HTTP status codes:
- **200** - Success
- **201** - Created
- **204** - No Content (successful deletion)
- **400** - Bad Request (validation errors)
- **404** - Not Found
- **500** - Internal Server Error

## Development

### Available Make Commands

```bash
make help          # Show available commands
make build         # Build the application
make run           # Run the application
make sqlc          # Generate SQLC code
make migrate-up    # Run migrations
make migrate-down  # Rollback migrations
make docker-up     # Start Docker containers
make docker-down   # Stop Docker containers
make test          # Run tests
make clean         # Clean build artifacts
```

## Production Considerations

- Environment variables should be properly configured
- Use SSL/TLS for database connections in production
- Configure appropriate log levels
- Set up proper monitoring and alerting
- Consider adding rate limiting
- Implement authentication/authorization as needed
- Add comprehensive test coverage
