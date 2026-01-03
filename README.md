# Go REST API - Clean Architecture Template

A production-ready Go REST API template built with Gin framework, following clean architecture principles. This project demonstrates a well-structured codebase that separates concerns into handlers, services, models, middleware, and routes.

## 🚀 Features

- **Clean Architecture**: Separation of concerns with handlers, services, and models
- **Middleware Support**: Authentication middleware for protected routes
- **Error Handling**: Centralized error handling with custom error types
- **RESTful API**: Standard REST endpoints with JSON responses
- **Request Validation**: Built-in request validation using Gin's binding
- **Structured Responses**: Consistent API response format

## 📁 Project Structure

```
Go/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── go.sum                  # Dependency checksums
│
├── internal/               # Internal application code (not importable by other projects)
│   ├── config/            # Configuration files
│   │
│   ├── handlers/          # HTTP request handlers (controllers)
│   │   ├── create_user.go
│   │   ├── get_user.go
│   │   └── error_handler.go
│   │
│   ├── middleware/        # HTTP middleware (auth, logging, etc.)
│   │   └── middleware.go
│   │
│   ├── models/            # Data models and domain entities
│   │   ├── user_model.go
│   │   ├── response.go
│   │   └── errors.go
│   │
│   ├── routes/            # Route definitions and grouping
│   │   └── routes.go
│   │
│   └── services/          # Business logic layer
│       ├── create_user_service.go
│       └── get_user_service.go
│
├── pkg/                    # Public packages (importable by other projects)
└── tmp/                    # Temporary build files
```

### Architecture Layers

- **Handlers**: Handle HTTP requests/responses, validate input, call services
- **Services**: Contain business logic, process data, return results
- **Models**: Define data structures, request/response types, and errors
- **Middleware**: Cross-cutting concerns (authentication, logging, etc.)
- **Routes**: Define API endpoints and apply middleware

## 🛠️ Getting Started

### Prerequisites

- Go 1.25.5 or higher
- Git

### Installation

1. **Clone or initialize the project:**
   ```bash
   git clone <your-repo-url>
   cd Go
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Build the application:**
   ```bash
   go build -o tmp/main .
   ```

4. **Run the application:**
   ```bash
   ./tmp/main
   ```
   
   Or run directly:
   ```bash
   go run main.go
   ```

The server will start on `http://localhost:8080`

## 📡 API Endpoints

### Base URL
```
http://localhost:8080
```

### Endpoints

#### 1. Create User
- **Method**: `POST`
- **Path**: `/users`
- **Auth**: Required (x-api-key header)
- **Request Body**:
  ```json
  {
    "name": "John Doe",
    "email": "john@example.com"
  }
  ```
- **Response** (201 Created):
  ```json
  {
    "success": true,
    "data": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com"
    }
  }
  ```

#### 2. Get User
- **Method**: `GET`
- **Path**: `/users/:id`
- **Auth**: Required (x-api-key header)
- **Response** (200 OK):
  ```json
  {
    "success": true,
    "data": {
      "id": "123",
      "name": "Vibav Mahendran"
    }
  }
  ```

### Authentication

All `/users/*` endpoints require authentication via the `x-api-key` header:

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -H "x-api-key: your-api-key-here" \
  -d '{"name": "John Doe", "email": "john@example.com"}'
```

**Note**: Currently, any non-empty `x-api-key` value is accepted. Update the middleware to implement proper API key validation.

## 🔧 Usage Examples

### Using cURL

**Create a user:**
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -H "x-api-key: my-secret-key" \
  -d '{
    "name": "Jane Smith",
    "email": "jane@example.com"
  }'
```

**Get a user:**
```bash
curl -X GET http://localhost:8080/users/123 \
  -H "x-api-key: my-secret-key"
```

### Using HTTPie

**Create a user:**
```bash
http POST localhost:8080/users \
  x-api-key:my-secret-key \
  name="Jane Smith" \
  email="jane@example.com"
```

**Get a user:**
```bash
http GET localhost:8080/users/123 \
  x-api-key:my-secret-key
```

## 🏗️ How to Extend This Template

### Adding a New Endpoint

1. **Create a model** in `internal/models/`:
   ```go
   type CreateProductRequest struct {
       Name  string `json:"name" binding:"required"`
       Price float64 `json:"price" binding:"required"`
   }
   ```

2. **Create a service** in `internal/services/`:
   ```go
   func CreateProduct(req models.CreateProductRequest) (*models.Product, error) {
       // Business logic here
       return product, nil
   }
   ```

3. **Create a handler** in `internal/handlers/`:
   ```go
   func CreateProduct(ctx *gin.Context) {
       var req models.CreateProductRequest
       if err := ctx.ShouldBindJSON(&req); err != nil {
           HandleError(ctx, models.ErrInvalidRequest)
           return
       }
       // Call service and return response
   }
   ```

4. **Register the route** in `internal/routes/routes.go`:
   ```go
   productRoutes := r.Group("/products")
   productRoutes.Use(middleware.AuthMiddleware)
   {
       productRoutes.POST("/", handlers.CreateProduct)
   }
   ```

### Adding New Middleware

Create a new middleware function in `internal/middleware/middleware.go`:

```go
func LoggingMiddleware(ctx *gin.Context) {
    start := time.Now()
    ctx.Next()
    duration := time.Since(start)
    log.Printf("Request: %s %s - Duration: %v", ctx.Request.Method, ctx.Request.URL.Path, duration)
}
```

Then apply it in routes:
```go
r.Use(middleware.LoggingMiddleware)
```

## 🧪 Testing

Run tests (when implemented):
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

## 📦 Dependencies

- **Gin**: Web framework for building REST APIs
- **UUID**: For generating unique identifiers

## 🔒 Security Notes

- The current authentication middleware accepts any non-empty API key
- For production, implement proper API key validation against a database or configuration
- Consider adding rate limiting, CORS, and input sanitization
- Use environment variables for sensitive configuration

## 📝 License

This is a template project. Modify as needed for your use case.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## 📚 Additional Resources

- [Gin Framework Documentation](https://gin-gonic.com/docs/)
- [Go Documentation](https://go.dev/doc/)
- [Clean Architecture in Go](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)

---

**Happy Coding! 🎉**

