# Go Authentication Server

A minimal authentication server with clean architecture, JWT-based authentication, and proper security practices.

## Features

- User registration (sign-up)
- User authentication (sign-in)
- Protected routes with JWT
- Password hashing with bcrypt
- SQLite database
- Clean separation of concerns
- Comprehensive error handling
- CORS support for frontend integration

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go           # Application entry point
├── internal/
│   ├── auth/
│   │   ├── handler.go        # HTTP handlers
│   │   ├── service.go        # Business logic
│   │   └── middleware.go     # JWT middleware
│   ├── user/
│   │   ├── model.go          # User model
│   │   └── repository.go     # Database operations
│   ├── config/
│   │   └── config.go         # Configuration
│   └── database/
│       └── database.go       # Database setup
├── go.mod
├── go.sum
└── README.md
```

## Architecture

- **Handler Layer**: HTTP request/response handling
- **Service Layer**: Business logic and validation
- **Repository Layer**: Database operations
- **Middleware**: Authentication and request processing

## Setup

### Prerequisites

- Go 1.25 or higher

### Installation

1. Clone the repository
2. Install dependencies:
```bash
go mod download
```

3. Run the server:
```bash
go run cmd/server/main.go
```

The server will start on `http://0.0.0.0:8080`

## Configuration

Set environment variables (optional):

```bash
export DB_PATH=./auth.db          # SQLite database path
export JWT_SECRET=your-secret-key # JWT signing key
export PORT=8080                   # Server port
export ALLOWED_ORIGINS=*           # CORS allowed origins (comma separated)
```

## API Endpoints

### Sign Up
```bash
POST /api/auth/signup
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}

Response: 201 Created
{
  "id": 1,
  "email": "user@example.com",
  "token": "eyJhbGc..."
}
```

### Sign In
```bash
POST /api/auth/signin
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}

Response: 200 OK
{
  "id": 1,
  "email": "user@example.com",
  "token": "eyJhbGc..."
}
```

### Get Current User (Protected)
```bash
GET /api/me
Authorization: Bearer <token>

Response: 200 OK
{
  "id": 1,
  "email": "user@example.com"
}
```

### Sign Out (Optional)
```bash
POST /api/auth/signout
Authorization: Bearer <token>

Response: 200 OK
{
  "message": "signed out successfully"
}
```

### Health Check
```bash
GET /health

Response: 200 OK
{
  "status": "healthy"
}
```

## Testing

Run unit tests:
```bash
go test ./...
```

Run with coverage:
```bash
go test -cover ./...
```

## Security Features

- **Password Hashing**: bcrypt with cost factor 12 (default)
- **JWT Tokens**: 24-hour expiration
- **Input Validation**: Email format and password requirements
- **SQL Injection Prevention**: Parameterized queries
- **Error Handling**: No sensitive data in error messages
- **CORS**: Configurable allowed origins

## Trade-offs & Design Decisions

### What's Included
- Simple JWT auth (stateless)
- SQLite for easy local development
- Password validation (min 8 characters)
- Clean architecture with separated concerns

### What's Not Included (For Production)
- HTTPS/TLS (use reverse proxy)
- Token refresh mechanism
- Rate limiting
- Email verification
- Password reset
- Token revocation/blacklist
- Role-based access control
- Audit logging
- Database migrations tool

## Example Usage

```bash
# Sign up
curl -X POST http://localhost:8080/api/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Sign in
curl -X POST http://localhost:8080/api/auth/signin \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Access protected route
curl -X GET http://localhost:8080/api/me \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Development Notes

- SQLite database file (`auth.db`) is created automatically
- JWT secret defaults to random value if not set (changes on restart)
- All passwords are hashed before storage
- Tokens expire after 24 hours

## License

MIT