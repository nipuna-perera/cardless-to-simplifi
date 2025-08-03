# Go Development Best Practices

This document provides comprehensive best practices for developing Go applications in this repository.

## Project Structure

Follow the standard Go project layout:

```
/
├── cmd/                    # Main applications
│   └── myapp/
│       └── main.go
├── internal/               # Private application and library code
│   ├── handlers/
│   ├── models/
│   └── services/
├── pkg/                    # Library code that's safe to use by external applications
├── api/                    # OpenAPI/Swagger specs, JSON schema files
├── web/                    # Web application specific components (static files, templates)
├── configs/                # Configuration file templates or default configs
├── deployments/            # IaaS, PaaS, system configs
├── test/                   # Additional external test apps and test data
├── docs/                   # Design and user documents
├── tools/                  # Supporting tools for this project
├── vendor/                 # Application dependencies (optional)
├── go.mod                  # Go module definition
├── go.sum                  # Go module checksums
├── Makefile               # Build automation
└── README.md
```

### Key Guidelines:
- Use `internal/` for private code that shouldn't be imported by other projects
- Use `pkg/` for code that can be safely imported by external applications
- Keep `main.go` files in `cmd/` directory with descriptive subdirectory names
- Group related functionality in packages with clear, single responsibilities

## Dependency Management

### Go Modules
```bash
# Initialize a new module
go mod init github.com/username/project-name

# Add dependencies
go get github.com/gorilla/mux@v1.8.0

# Update dependencies
go get -u ./...

# Clean up unused dependencies
go mod tidy

# Verify dependencies
go mod verify
```

### Best Practices:
- Always use semantic versioning for releases
- Pin to specific versions in production
- Regularly update dependencies for security patches
- Use `go mod vendor` for reproducible builds if needed
- Review dependency licenses before adding them

## Code Style

### Idiomatic Go Conventions:
- Use `gofmt` to format code consistently
- Follow effective Go naming conventions:
  - Use camelCase for unexported names
  - Use PascalCase for exported names
  - Use short, descriptive variable names
  - Prefer `i` over `index`, `r` over `reader`

### Formatting and Linting:
```bash
# Format code
go fmt ./...

# Run static analysis
go vet ./...

# Use golangci-lint for comprehensive linting
golangci-lint run
```

### Code Organization:
- Keep functions small and focused
- Use interfaces to define behavior
- Prefer composition over inheritance
- Handle errors explicitly, don't ignore them
- Use meaningful package names that describe their purpose

## Testing

### Unit Testing:
```go
// example_test.go
package main

import (
    "testing"
)

func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive numbers", 2, 3, 5},
        {"negative numbers", -1, -2, -3},
        {"zero", 0, 5, 5},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

### Testing Commands:
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run benchmarks
go test -bench=. ./...

# Run tests with race detection
go test -race ./...
```

### Testing Best Practices:
- Write tests before or alongside your code
- Use table-driven tests for multiple scenarios
- Test both success and failure cases
- Mock external dependencies
- Aim for high test coverage (>80%)
- Use testify for assertions and mocking

## Error Handling

### Best Practices:
```go
// Wrap errors with context
if err != nil {
    return fmt.Errorf("failed to process user %s: %w", userID, err)
}

// Create custom error types for specific cases
type ValidationError struct {
    Field string
    Value interface{}
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("invalid value %v for field %s", e.Value, e.Field)
}

// Use errors.Is and errors.As for error checking
if errors.Is(err, ErrNotFound) {
    // handle not found case
}

var validationErr ValidationError
if errors.As(err, &validationErr) {
    // handle validation error
}
```

### Logging:
```go
// Use structured logging
import "log/slog"

logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.Info("processing request", "user_id", userID, "action", "create")
logger.Error("database connection failed", "error", err)
```

## Documentation

### Go Doc Comments:
```go
// Package calculator provides basic arithmetic operations.
package calculator

// Add returns the sum of two integers.
// It handles integer overflow by returning the maximum int value.
func Add(a, b int) int {
    // implementation
}

// Calculator provides arithmetic operations with history tracking.
type Calculator struct {
    history []Operation
}

// NewCalculator creates a new Calculator instance with empty history.
func NewCalculator() *Calculator {
    return &Calculator{
        history: make([]Operation, 0),
    }
}
```

### Documentation Commands:
```bash
# Generate and serve documentation locally
go doc -http=:6060

# View package documentation
go doc package/path

# View function documentation
go doc package/path.Function
```

## Build and Run

### Basic Commands:
```bash
# Build the application
go build -o bin/myapp cmd/myapp/main.go

# Run the application
go run cmd/myapp/main.go

# Cross-compile for different platforms
GOOS=linux GOARCH=amd64 go build -o bin/myapp-linux cmd/myapp/main.go
GOOS=windows GOARCH=amd64 go build -o bin/myapp.exe cmd/myapp/main.go
```

### Makefile Example:
```makefile
.PHONY: build test clean run

BINARY_NAME=myapp
BINARY_PATH=./bin/$(BINARY_NAME)

build:
	go build -o $(BINARY_PATH) cmd/myapp/main.go

test:
	go test -race -cover ./...

clean:
	go clean
	rm -rf bin/

run:
	go run cmd/myapp/main.go

install-deps:
	go mod download
	go mod tidy

lint:
	golangci-lint run

.DEFAULT_GOAL := build
```

### Deployment:
- Use multi-stage Docker builds for smaller images
- Set appropriate build flags for production (`-ldflags="-s -w"`)
- Consider using Go's built-in profiling tools for performance monitoring

## Security

### Best Practices:
1. **Input Validation:**
   ```go
   func validateEmail(email string) error {
       if !regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`).MatchString(email) {
           return errors.New("invalid email format")
       }
       return nil
   }
   ```

2. **SQL Injection Prevention:**
   ```go
   // Use parameterized queries
   stmt, err := db.Prepare("SELECT * FROM users WHERE id = ?")
   if err != nil {
       return err
   }
   rows, err := stmt.Query(userID)
   ```

3. **Environment Variables:**
   ```go
   // Never hardcode secrets
   dbPassword := os.Getenv("DB_PASSWORD")
   if dbPassword == "" {
       log.Fatal("DB_PASSWORD environment variable is required")
   }
   ```

4. **HTTP Security:**
   ```go
   // Set security headers
   w.Header().Set("X-Content-Type-Options", "nosniff")
   w.Header().Set("X-Frame-Options", "DENY")
   w.Header().Set("X-XSS-Protection", "1; mode=block")
   ```

### Security Checklist:
- Use HTTPS in production
- Validate and sanitize all inputs
- Use parameterized queries for databases
- Implement proper authentication and authorization
- Keep dependencies updated
- Use secrets management for sensitive data
- Enable security scanning in CI/CD

## Useful Tools

### Essential Tools:
```bash
# Install recommended tools
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/air-verse/air@latest  # Live reload
go install github.com/swaggo/swag/cmd/swag@latest  # API documentation
```

### Development Tools:
- **goimports**: Automatically add/remove imports
- **golangci-lint**: Comprehensive linting
- **air**: Live reload during development
- **dlv** (Delve): Go debugger
- **pprof**: Performance profiling
- **go-swagger**: API documentation generation

### VS Code Extensions:
- Go (by Google): Official Go extension
- Go Test Explorer: Test management
- Go Outliner: Code navigation
- Rest Client: API testing

### IDE Configuration:
```json
// .vscode/settings.json
{
    "go.formatTool": "goimports",
    "go.lintTool": "golangci-lint",
    "go.testFlags": ["-v", "-race"],
    "go.coverOnSave": true,
    "go.coverShowCounts": true
}
```

## Additional Best Practices

### Performance:
- Use profiling to identify bottlenecks
- Prefer sync.Pool for frequently allocated objects
- Use buffered channels appropriately
- Avoid premature optimization

### Concurrency:
- Follow the principle: "Don't communicate by sharing memory; share memory by communicating"
- Use context for cancellation and timeouts
- Be careful with goroutine leaks
- Use sync package primitives when channels aren't appropriate

### Monitoring:
- Implement health checks
- Add metrics using prometheus
- Use structured logging
- Implement proper observability (traces, metrics, logs)

---

Following these practices will help ensure your Go applications are maintainable, secure, and performant. Remember to adapt these guidelines to your specific project requirements and team preferences.
