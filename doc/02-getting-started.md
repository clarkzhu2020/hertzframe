# Getting Started

This guide will help you set up and run your first HertzFrame application.

## Prerequisites

- **Go 1.20 or higher**
- **Git** for version control
- **SQLite, MySQL, or PostgreSQL** (optional, SQLite works out of the box)

## Installation

### 1. Clone the Repository

```bash
git clone https://github.com/your-org/hertzframe.git
cd hertzframe
```

### 2. Initialize Go Modules

```bash
go mod init hertzframe
go mod tidy
```

### 3. Set Up Environment

Copy the example environment file:

```bash
cp .env.example .env
```

Or use the Artisan command:

```bash
go run . env:example
```

### 4. Configure Your Environment

Edit the `.env` file to match your setup:

```env
# Application Configuration
APP_NAME=HertzFrame
APP_ENV=local
APP_DEBUG=true
APP_HOST=127.0.0.1
APP_PORT=8888

# Database Configuration  
DB_CONNECTION=sqlite
DB_DATABASE=hertzframe.db

# Logging
LOG_CHANNEL=daily
LOG_LEVEL=debug
```

## First Run

### Start the Development Server

```bash
go run . serve
```

You should see output similar to:

```
2024/01/01 10:00:00 Booting service providers...
Container service provider booted successfully
Database service provider booted successfully
🚀 Application started: HertzFrame application starting
HertzFrame server starting on 127.0.0.1:8888
[Info] HERTZ: HTTP server listening on address=127.0.0.1:8888
```

### Test Your Application

Visit `http://localhost:8888` in your browser or use curl:

```bash
# Health check
curl http://localhost:8888/api/v1/health

# Configuration endpoint
curl http://localhost:8888/api/v1/config
```

## Project Structure

Your HertzFrame project follows this structure:

```
hertzframe/
├── app/                    # Application code
│   ├── http/
│   │   ├── controllers/    # HTTP controllers
│   │   └── middleware/     # Custom middleware
│   ├── models/            # Data models
│   ├── events/            # Application events
│   ├── listeners/         # Event listeners
│   └── jobs/              # Queue jobs
├── bootstrap/             # Application bootstrap
├── config/                # Configuration files
├── database/              # Database related
│   ├── migrations/        # Database migrations
│   ├── factories/         # Model factories
│   └── seeders/           # Database seeders
├── framework/             # Framework core
│   ├── config/            # Configuration system
│   ├── database/          # Database layer
│   ├── routing/           # HTTP routing
│   ├── middleware/        # Middleware system
│   ├── providers/         # Service providers
│   ├── events/            # Event system
│   ├── queue/             # Queue system
│   ├── logging/           # Logging system
│   └── artisan/           # CLI system
├── routes/                # Route definitions
├── storage/               # Storage directory
│   └── logs/              # Log files
├── doc/                   # Documentation
├── .env.example           # Environment template
└── main.go                # Application entry point
```

## Your First Controller

### Generate a Controller

```bash
go run . make controller WelcomeController
```

This creates `app/http/controllers/WelcomeController.go`:

```go
package controllers

import (
    "context"
    "hertzframe/framework/controllers"
    
    "github.com/cloudwego/hertz/pkg/app"
    "github.com/cloudwego/hertz/pkg/common/utils"
)

type WelcomeController struct {
    controllers.BaseController
}

func (ctrl *WelcomeController) Index(ctx context.Context, c *app.RequestContext) {
    c.JSON(200, utils.H{
        "message": "Welcome to HertzFrame!",
        "status":  "success",
    })
}
```

### Add a Route

Edit `routes/web.go` to add your route:

```go
func RegisterWebRoutes(router *routing.Router) {
    // Welcome route
    welcomeController := &controllers.WelcomeController{}
    router.GET("/welcome", welcomeController.Index)
    
    // ... existing routes
}
```

### Test Your Controller

Restart the server and visit `http://localhost:8888/welcome`:

```bash
curl http://localhost:8888/welcome
```

## Your First Model

### Generate a Model

```bash
go run . make model User
```

This creates `app/models/User.go`:

```go
package models

import (
    "hertzframe/framework/database"
    "gorm.io/gorm"
)

type User struct {
    ID       uint   `json:"id" gorm:"primaryKey"`
    Name     string `json:"name" gorm:"size:255;not null"`
    Email    string `json:"email" gorm:"size:255;not null;unique"`
    Password string `json:"-" gorm:"size:255;not null"`
    
    // Timestamps
    CreatedAt int64 `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt int64 `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for the User model
func (User) TableName() string {
    return "users"
}

// Create a new user
func (u *User) Create() error {
    return database.GetDB().Create(u).Error
}

// Find user by ID
func (u *User) FindByID(id uint) error {
    return database.GetDB().First(u, id).Error
}
```

### Create a Migration

```bash
go run . make migration CreateUsersTable
```

Edit the generated migration in `database/migrations/`:

```go
package migrations

import (
    "hertzframe/app/models"
    "hertzframe/framework/database"
)

func CreateUsersTable() error {
    db := database.GetDB()
    return db.AutoMigrate(&models.User{})
}

func DropUsersTable() error {
    db := database.GetDB()
    return db.Migrator().DropTable(&models.User{})
}
```

### Run the Migration

```bash
go run . migrate
```

## Available Artisan Commands

HertzFrame provides a rich set of CLI commands:

### Make Commands
```bash
go run . make controller UserController
go run . make model Post
go run . make middleware Auth
go run . make migration CreatePostsTable
go run . make factory UserFactory
go run . make seeder UserSeeder
go run . make event UserRegistered
go run . make listener SendWelcomeEmail
go run . make job ProcessOrder
```

### Database Commands
```bash
go run . migrate                # Run migrations
go run . migrate:rollback       # Rollback migrations
go run . db:seed               # Run database seeders
```

### Queue Commands
```bash
go run . queue:work            # Start queue worker
go run . queue:failed          # List failed jobs
go run . queue:retry [job-id]  # Retry failed job
go run . queue:flush           # Clear failed jobs
```

### Server Commands
```bash
go run . serve                 # Start development server
```

### Environment Commands
```bash
go run . env:example           # Copy .env.example to .env
```

## Configuration

### Environment Variables

HertzFrame uses `.env` files for configuration, following Goravel's patterns:

```go
import "hertzframe/framework/config"

// Get application environment
env := config.Env() // returns "local", "production", etc.

// Get environment variables with defaults
appName := config.Env("APP_NAME", "HertzFrame")
dbHost := config.Env("DB_HOST", "localhost")

// Access configuration values
debug := config.GetBool("app.debug")
port := config.GetString("app.port")
```

### Configuration Files

YAML configuration files in `config/` provide structured settings:

```yaml
# config/app.yaml
app:
  name: "HertzFrame"
  env: "local"
  debug: true
  host: "127.0.0.1"
  port: "8888"

database:
  default: "sqlite"
  connections:
    sqlite:
      driver: "sqlite"
      database: "hertzframe.db"
```

## Next Steps

Now that you have a working HertzFrame application:

1. **Learn the Architecture** - [Architecture Guide](./03-architecture.md)
2. **Understand Configuration** - [Configuration Guide](./04-configuration.md)
3. **Build APIs** - [Routing Guide](./05-routing.md)
4. **Work with Data** - [Database Guide](./08-database.md)
5. **Handle Events** - [Events Guide](./10-events-listeners.md)

## Troubleshooting

### Common Issues

**Port Already in Use**
```bash
# Kill processes using port 8888
lsof -ti:8888 | xargs kill -9
```

**Database Connection Issues**
- Check your `.env` file database settings
- Ensure database files/servers are accessible
- Verify database drivers are properly installed

**Module Import Issues**
- Run `go mod tidy` to resolve dependencies
- Check import paths use `hertzframe/` prefix

## Getting Help

- Check the [Documentation](./README.md)
- Review [API Reference](./18-api-reference.md)
- Look at example controllers and models
- Check the framework source code for patterns