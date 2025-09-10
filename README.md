# HertzFrame

HertzFrame is a web application framework built on CloudWeGo's Hertz HTTP framework, inspired by Laravel and Goravel. It provides a complete development environment with an Artisan-like CLI tool, ORM integration, routing system, middleware support, and more.

## Features

- Built on CloudWeGo's Hertz for high performance
- Laravel/Goravel-inspired development model
- Artisan-like CLI tool for code generation
- ORM integration with GORM
- Flexible routing system
- Middleware support
- Configuration management
- Service provider system for dependency injection

## Requirements

- Go 1.16 or higher
- Git

## Installation

### 1. Clone the repository

```bash
git clone <repository-url>
cd hertzframe
```

### 2. Initialize Go modules

```bash
go mod init hertzframe
go mod tidy
```

## Building the Project

### Build the main application

```bash
go build -o hertzframe .
```

### Build the Artisan CLI tool

```bash
go build -o artisan cmd/artisan/main.go
```

## Running the Application

### Start the development server

```bash
./hertzframe
```

By default, the server will start on `http://127.0.0.1:8888`.

### Using the Artisan CLI

```bash
./artisan
```

This will show all available commands.

## Artisan Commands

### Make Commands

Generate various application components:

```bash
# Create a controller
./artisan make controller UserController

# Create a model
./artisan make model User

# Create middleware
./artisan make middleware Auth

# Create a migration
./artisan make migration CreateUserTable
```

### Database Commands

Manage database migrations:

```bash
# Run migrations
./artisan migrate

# Rollback migrations
./artisan migrate:rollback
```

### Server Commands

```bash
# Start the development server
./artisan serve
```

## Project Structure

```
hertzframe/
├── app/                    # Application core code
│   ├── http/
│   │   ├── controllers/    # Controllers
│   │   ├── middleware/     # Middleware
│   │   └── requests/       # Form requests
│   ├── models/             # Data models
│   └── providers/          # Service providers
├── bootstrap/              # Application bootstrap files
├── cmd/                    # Command line tools
│   └── artisan/            # Artisan CLI tool
├── config/                 # Configuration files
├── database/               # Database related files
│   └── migrations/         # Database migrations
├── framework/              # Framework core
│   ├── artisan/            # Artisan command system
│   ├── config/             # Configuration system
│   ├── controllers/        # Base controllers
│   ├── database/           # Database integration
│   ├── http/               # HTTP kernel
│   ├── middleware/         # Middleware system
│   ├── providers/          # Service providers
│   ├── routing/            # Routing system
│   └── validation/         # Validation system
├── public/                 # Public assets
├── resources/              # Views and raw assets
├── routes/                 # Route definitions
├── storage/                # File storage
│   └── logs/               # Log files
└── tests/                  # Automated tests
```

## Configuration

Configuration files are located in the `config/` directory. The main configuration file is `config/app.yaml`.

### Environment Configuration

Set your application environment in `config/app.yaml`:

```yaml
app:
  name: "HertzFrame"
  env: "local"  # local, production
  debug: true
  host: "127.0.0.1"
  port: "8888"
```

### Database Configuration

Configure your database connections in `config/app.yaml`:

```yaml
database:
  default: "sqlite"
  connections:
    sqlite:
      driver: "sqlite"
      database: "storage/database.db"
    mysql:
      driver: "mysql"
      host: "127.0.0.1"
      port: "3306"
      database: "hertzframe"
      username: "root"
      password: ""
```

## Routing

Define your routes in `routes/web.go`:

```go
// RegisterWebRoutes registers all web routes
func RegisterWebRoutes(router *routing.Router) {
    // Welcome route
    router.GET("/", func(ctx context.Context, c *app.RequestContext) {
        c.JSON(200, utils.H{
            "message": "Welcome to HertzFrame!",
        })
    })
    
    // API route group
    api := router.Group("/api")
    {
        api.GET("/ping", func(ctx context.Context, c *app.RequestContext) {
            c.JSON(200, utils.H{
                "message": "pong",
            })
        })
    }
}
```

## Controllers

Generate controllers using Artisan:

```bash
./artisan make controller PostController
```

Controllers extend the base resource controller:

```go
type PostController struct {
    controllers.BaseResourceController
}

func (ctrl *PostController) Index(ctx context.Context, c *app.RequestContext) {
    ctrl.BaseResourceController.Index(ctx, c)
}
```

## Models

Generate models using Artisan:

```bash
./artisan make model Post
```

Models use GORM for ORM functionality:

```go
type Post struct {
    ID        uint           `gorm:"primarykey"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index"`
    
    // Add your model fields here
}
```

## Middleware

Generate middleware using Artisan:

```bash
./artisan make middleware Auth
```

Middleware implementation:

```go
func Auth() app.HandlerFunc {
    return func(ctx context.Context, c *app.RequestContext) {
        // Add your middleware logic here
        
        // Continue to next middleware/handler
        c.Next(ctx)
    }
}
```

## Database Migrations

Generate migrations using Artisan:

```bash
./artisan make migration CreateUsersTable
```

Migration files are created in `database/migrations/`:

```go
// Up20250910142010 migration up
func Up20250910142010(db *gorm.DB) error {
    // Add your migration logic here
    return nil
}

// Down20250910142010 migration down
func Down20250910142010(db *gorm.DB) error {
    // Add your rollback logic here
    return nil
}
```

## Service Providers

Service providers are located in `framework/providers/` and manage the bootstrapping of application services.

## Testing

Run tests using Go's built-in testing tools:

```bash
go test ./...
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- [CloudWeGo/Hertz](https://github.com/cloudwego/hertz) - High-performance HTTP framework
- [GORM](https://gorm.io/) - ORM library for Go
- [Cobra](https://github.com/spf13/cobra) - CLI library
- [Viper](https://github.com/spf13/viper) - Configuration solution