# Golang API Template

A minimal, production-ready Golang API template with clean architecture, authentication, and essential features to kickstart your development.

## Features

- **Clean Architecture** with proper separation of concerns (Domain, Infrastructure, API layers)
- **JWT Authentication** with secure password hashing
- **PostgreSQL** database with migrations and type-safe queries
- **RESTful API** with middleware chain (CORS, logging, recovery)
- **User Management** (signup, signin, profile management)
- **Database Migrations** with golang-migrate
- **Type-safe Database Operations** using Go-Jet ORM
- **Structured Logging** with zerolog
- **Configuration Management** via environment variables
- **Health Checks** and graceful shutdown
- **Cursor-based Pagination** for efficient data fetching
- **Integration Testing** setup

## Tech Stack

- **Framework**: Chi router
- **Database**: PostgreSQL with pgx driver
- **ORM**: Go-Jet for type-safe queries
- **Auth**: JWT with golang-jwt
- **Logging**: zerolog
- **Migration**: golang-migrate
- **Testing**: testify
- **Containerization**: Docker Compose (PostgreSQL)

## Quick Start

### Prerequisites

- Go 1.24.4 or later
- Docker and Docker Compose
- golang-migrate CLI tool
- jet CLI tool (for database model generation)

### Installation

1. Clone the template:

```bash
git clone <your-repo-url> my-api
cd my-api
```

2. Install golang-migrate and jet:

```bash
# Install migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Install jet
go install github.com/go-jet/jet/v2/cmd/jet@latest
```

3. Start PostgreSQL:

```bash
make postgres-up
```

4. Create database and run migrations:

```bash
make create-db
make migrate-up
```

5. Generate database models:

```bash
make gen-db-models
```

6. Start the server:

```bash
make server-run
```

The API will be available at `http://localhost:8090`

## Project Structure

```
├── server/
│   ├── cmd/main.go                 # Application entry point
│   ├── internal/
│   │   ├── api/                    # HTTP handlers and routing
│   │   ├── bootstrap/              # Dependency injection
│   │   ├── domain/                 # Business logic and entities
│   │   │   ├── auth/               # Authentication domain
│   │   │   ├── profile/            # User profile domain
│   │   │   └── interfaces/         # Domain interfaces
│   │   ├── infrastructure/         # External dependencies
│   │   │   └── internal/
│   │   │       ├── repository/     # Database operations
│   │   │       └── storage/        # File storage
│   │   ├── tests/                  # Integration tests
│   │   └── workflows/              # Business workflows
│   ├── pkg/                        # Shared utilities
│   │   ├── appconfig/              # Configuration management
│   │   ├── apperror/               # Error handling
│   │   ├── applog/                 # Logging utilities
│   │   └── utils/                  # Common utilities
│   ├── compose.yml                 # PostgreSQL container
└── Makefile                        # Build and development tasks
```

## API Endpoints

### Public Endpoints

- `GET /api/v1/pub/health` - Health check
- `GET /api/v1/pub/ping` - Simple ping endpoint
- `POST /api/v1/pub/auth/signup` - User registration
- `POST /api/v1/pub/auth/signin` - User authentication

### Protected Endpoints (require JWT token)

- `GET /api/v1/auth/profile` - Get current user profile
- `PUT /api/v1/profile` - Update user profile
- `GET /api/v1/system/info` - System information

## Configuration

The application uses environment variables for configuration.
Copy and modify `server/dev.env`:

```bash
# Copy from the example env file
cp .env.example dev.env

# Server
SERVER__PORT=8090
SERVER__ADDR=localhost:8090

# Database
DB__NAME=your_db_name
DB__USER=your_db_user
DB__PASS=your_db_password
DB__HOST__PORT=15435

# Auth
AUTH__JWT__KEY=your-secret-jwt-key-min-32-chars
AUTH__JWT__TOKEN_TIMEOUT_MIN=43200

# Logging
LOG__LEVEL=debug
```

## Development Commands

```bash
# Database operations
make postgres-up          # Start PostgreSQL container
make postgres-down        # Stop PostgreSQL container
make create-db            # Create database
make drop-db              # Drop database
make migrate-up           # Run migrations
make migrate-down         # Rollback one migration
make migrate-create       # Create new migration files
make gen-db-models        # Generate database models

# Server operations
make server-build         # Build the application
make server-run           # Build and run the server
make server-test          # Run tests

# Cleanup
make server-nuke          # Remove containers and generated data
```

## Authentication

The API uses JWT tokens for authentication:

1. **Sign up**: `POST /api/v1/pub/auth/signup`

```json
{
  "email": "user@example.com",
  "password": "securePassword123",
  "name": "User Name"
}
```

2. **Sign in**: `POST /api/v1/pub/auth/signin`

```json
{
  "email": "user@example.com",
  "password": "securePassword123"
}
```

3. **Use token**: Include in Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Database Migrations

Create a new migration:

```bash
MIGRATION_FILE_NAME=add_users_table make migrate-create
```

This creates two files:

- `000002_add_users_table.up.sql` - Forward migration
- `000002_add_users_table.down.sql` - Rollback migration

After editing the migration files:

```bash
make migrate-up           # Apply migrations
make gen-db-models        # Regenerate models
```

## Testing

Run the test suite:

```bash
make server-test
```

The template includes integration tests that:

- Test database connectivity
- Validate API endpoints
- Check authentication flows

## Architecture Patterns

### Clean Architecture

- **Domain Layer**: Business entities and logic
- **Infrastructure Layer**: Database, external services
- **API Layer**: HTTP handlers and middleware

### CQRS Pattern

- **Commands**: Write operations with validation
- **Queries**: Read operations with filtering
- **Handlers**: Execute commands and queries
- **Sanitizers**: Input validation and security

### Repository Pattern

- Interface-based repository contracts
- Type-safe database operations
- Proper error handling and mapping

### Workflows

Workflows are to be used for cross-domain write operations. However, use them only when absolutely necessary; each domain should handle its own operations independently whenever possible.

- Define workflows in the `workflows` package to coordinate between different domains
- Use domain handlers to encapsulate business logic within each domain
- Ensure transactional integrity:
  - Use one of the domain's repository to initiate a transaction
  - Then create command_handlers with that transaction
  - Use the new transactional handlers to perform all the operations
  - Commit or rollback accordingly
  - Document each workflow with clear steps and involved domains for better maintainability
- Example: User registration involving authentication and profile management domains

## Implementation Guidelines

### Error Management

- Use `AppError` for wrapping all domain errors
- Include location context using `NewAppError(err, "location")`

### Repository Pattern

- Implement `RepositoryTx[TRepo]` interface for transactional support
- Use the WithTx pattern for transaction handling
- Keep SQL-specific code in the infrastructure layer

### Logging

- Extract logger from request, if available otherwise from the `App.Logger`
- Include relevant context fields using the chaining method `WithMetadata`
  - Top layers should add the context fields
  - Lower layers can add the context fields, if they have generated new fields

## Error Handling

The template uses a structured error system:

```go
// Domain errors
var ErrUserNotFound = errors.New("user not found")

// App errors with context
return apperror.NewAppError(ErrUserNotFound, "UserService.GetUser")
```

Errors are automatically logged and return appropriate HTTP status codes.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Run `make server-test` to ensure tests pass
6. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Customization

To customize this template for your project:

1. Replace "chalo" with your project name in:

   - `server/go.mod`
   - All import statements
   - Configuration files

2. Modify the domain models in `server/internal/domain/`

3. Update database migrations in `server/internal/infrastructure/internal/repository/internal/migrations/`

4. Customize API endpoints in `server/internal/api/`

---

**Happy coding!** 🚀
