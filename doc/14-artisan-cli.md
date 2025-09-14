# Artisan CLI

HertzFrame includes a powerful command-line interface called Artisan, inspired by Laravel's Artisan tool. It provides commands for code generation, database management, queue processing, and application maintenance.

## Overview

Artisan is built using the Cobra CLI library and provides a Laravel-like command experience for Go developers. All commands are executed through the main application binary.

## Available Commands

### Make Commands

Generate various application components:

```bash
# Controllers
go run . make controller UserController
go run . make controller API/PostController  # With subdirectory

# Models
go run . make model User
go run . make model Blog/Post               # With namespace

# Middleware
go run . make middleware Auth
go run . make middleware CORS

# Database
go run . make migration CreateUsersTable
go run . make factory UserFactory
go run . make seeder UserSeeder

# Events & Listeners
go run . make event UserRegistered
go run . make listener SendWelcomeEmail

# Queue Jobs
go run . make job ProcessOrder
go run . make job SendNotification
```

### Database Commands

Manage database schema and data:

```bash
# Migrations
go run . migrate                    # Run pending migrations
go run . migrate:rollback          # Rollback last migration batch

# Seeders
go run . db:seed                   # Run all seeders
go run . db:seed UserSeeder        # Run specific seeder
```

### Queue Commands

Manage background job processing:

```bash
# Worker Management
go run . queue:work               # Start processing jobs
go run . queue:work high          # Process specific queue

# Failed Jobs
go run . queue:failed             # List failed jobs
go run . queue:retry [job-id]     # Retry specific failed job
go run . queue:flush              # Clear all failed jobs
```

### Server Commands

Development server management:

```bash
# Development Server
go run . serve                    # Start development server
```

### Environment Commands

Environment file management:

```bash
# Environment Setup
go run . env:example              # Copy .env.example to .env
```

### Cache Commands

Application cache management:

```bash
# Cache Management
go run . cache:clear              # Clear application cache
```

### Container Commands

Dependency injection container management:

```bash
# Container Management
go run . container bind [interface] [implementation]
go run . container complete
```

### SQL to Model Conversion

Convert SQL schema to GORM models and migrations:

```bash
# Convert SQL statement to model and migration
go run . sql2mod "CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(100), email VARCHAR(100) UNIQUE)"

# Convert SQL from file to model and migration
go run . sql2mod database/schema/users.sql

# With custom model name
go run . sql2mod -m User "CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(100), email VARCHAR(100) UNIQUE)"

# With custom table name
go run . sql2mod -t user_table database/schema/users.sql

# With both custom model and table names
go run . sql2mod -m User -t user_table database/schema/users.sql

# Generate only model (skip migration)
go run . sql2mod --no-migration "CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(100))"

# Generate only migration (skip model)
go run . sql2mod --no-model "CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(100))"
```

## Code Generation

### Controllers

Generate HTTP controllers with standard CRUD methods:

```bash
go run . make controller UserController
```

Generated controller (`app/http/controllers/UserController.go`):

```go
package controllers

import (
    "context"
    "hertzframe/framework/controllers"
    
    "github.com/cloudwego/hertz/pkg/app"
    "github.com/cloudwego/hertz/pkg/common/utils"
)

type UserController struct {
    controllers.BaseController
}

// Index handles GET /users
func (ctrl *UserController) Index(ctx context.Context, c *app.RequestContext) {
    c.JSON(200, utils.H{
        "message": "User list",
        "data":    []interface{}{},
    })
}

// Show handles GET /users/:id
func (ctrl *UserController) Show(ctx context.Context, c *app.RequestContext) {
    id := c.Param("id")
    c.JSON(200, utils.H{
        "message": "User details",
        "id":      id,
    })
}

// Store handles POST /users
func (ctrl *UserController) Store(ctx context.Context, c *app.RequestContext) {
    c.JSON(201, utils.H{
        "message": "User created",
    })
}

// Update handles PUT /users/:id
func (ctrl *UserController) Update(ctx context.Context, c *app.RequestContext) {
    id := c.Param("id")
    c.JSON(200, utils.H{
        "message": "User updated",
        "id":      id,
    })
}

// Destroy handles DELETE /users/:id
func (ctrl *UserController) Destroy(ctx context.Context, c *app.RequestContext) {
    id := c.Param("id")
    c.JSON(200, utils.H{
        "message": "User deleted",
        "id":      id,
    })
}
```

### Models

Generate GORM models with common methods:

```bash
go run . make model User
```

Generated model (`app/models/User.go`):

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

// Update user
func (u *User) Update() error {
    return database.GetDB().Save(u).Error
}

// Delete user
func (u *User) Delete() error {
    return database.GetDB().Delete(u).Error
}

// Get all users
func GetAllUsers() ([]User, error) {
    var users []User
    err := database.GetDB().Find(&users).Error
    return users, err
}
```

### Middleware

Generate HTTP middleware:

```bash
go run . make middleware Auth
```

Generated middleware (`app/http/middleware/Auth.go`):

```go
package middleware

import (
    "context"
    "hertzframe/framework/middleware"
    
    "github.com/cloudwego/hertz/pkg/app"
)

type Auth struct {
    middleware.BaseMiddleware
}

func NewAuth() *Auth {
    return &Auth{}
}

func (m *Auth) Handle(ctx context.Context, c *app.RequestContext) {
    // Add your authentication logic here
    // Example:
    // token := c.GetHeader("Authorization")
    // if token == "" {
    //     c.JSON(401, map[string]interface{}{
    //         "error": "Unauthorized",
    //     })
    //     c.Abort()
    //     return
    // }
    
    // Continue to next middleware/handler
    c.Next(ctx)
}
```

### Migrations

Generate database migrations:

```bash
go run . make migration CreateUsersTable
```

Generated migration (`database/migrations/[timestamp]_create_users_table.go`):

```go
package migrations

import (
    "hertzframe/app/models"
    "hertzframe/framework/database"
)

// CreateUsersTable creates the users table
func CreateUsersTable() error {
    db := database.GetDB()
    return db.AutoMigrate(&models.User{})
}

// DropUsersTable drops the users table
func DropUsersTable() error {
    db := database.GetDB()
    return db.Migrator().DropTable(&models.User{})
}
```

### Factories

Generate model factories for testing and seeding:

```bash
go run . make factory UserFactory
```

Generated factory (`database/factories/UserFactory.go`):

```go
package factories

import (
    "hertzframe/app/models"
    "hertzframe/framework/database"
)

// UserFactory creates User instances for testing and seeding
type UserFactory struct {
    count int
}

// NewUserFactory creates a new UserFactory instance
func NewUserFactory() *UserFactory {
    return &UserFactory{count: 1}
}

// Count sets the number of instances to create
func (f *UserFactory) Count(count int) *UserFactory {
    f.count = count
    return f
}

// Make creates User instances without saving to database
func (f *UserFactory) Make() []models.User {
    users := make([]models.User, f.count)
    
    for i := 0; i < f.count; i++ {
        users[i] = models.User{
            Name:     "User " + fmt.Sprintf("%d", i+1),
            Email:    fmt.Sprintf("user%d@example.com", i+1),
            Password: "password123",
        }
    }
    
    return users
}

// Create creates and saves User instances to database
func (f *UserFactory) Create() ([]models.User, error) {
    users := f.Make()
    
    db := database.GetDB()
    if err := db.Create(&users).Error; err != nil {
        return nil, err
    }
    
    return users, nil
}
```

### Seeders

Generate database seeders:

```bash
go run . make seeder UserSeeder
```

Generated seeder (`database/seeders/UserSeeder.go`):

```go
package seeders

import (
    "hertzframe/database/factories"
    "fmt"
)

// UserSeeder seeds the users table
func UserSeeder() error {
    fmt.Println("Seeding users...")
    
    // Create 10 users using factory
    factory := factories.NewUserFactory().Count(10)
    users, err := factory.Create()
    if err != nil {
        return err
    }
    
    fmt.Printf("Created %d users successfully\n", len(users))
    return nil
}
```

### Events

Generate application events:

```bash
go run . make event UserRegistered
```

Generated event (`app/events/UserRegistered.go`):

```go
package events

import (
    "hertzframe/framework/events"
)

// UserRegistered event
type UserRegistered struct {
    events.BaseEvent
    UserID uint   `json:"user_id"`
    Email  string `json:"email"`
}

// NewUserRegistered creates a new UserRegistered event
func NewUserRegistered(userID uint, email string) *UserRegistered {
    return &UserRegistered{
        BaseEvent: events.BaseEvent{
            Name:      "UserRegistered",
            Timestamp: events.Now(),
        },
        UserID: userID,
        Email:  email,
    }
}

// GetName returns the event name
func (e *UserRegistered) GetName() string {
    return e.Name
}

// GetData returns the event data
func (e *UserRegistered) GetData() map[string]interface{} {
    return map[string]interface{}{
        "user_id": e.UserID,
        "email":   e.Email,
    }
}
```

### Listeners

Generate event listeners:

```bash
go run . make listener SendWelcomeEmail
```

Generated listener (`app/listeners/SendWelcomeEmail.go`):

```go
package listeners

import (
    "fmt"
    "hertzframe/framework/events"
)

// SendWelcomeEmail listener
type SendWelcomeEmail struct{}

// NewSendWelcomeEmail creates a new SendWelcomeEmail listener
func NewSendWelcomeEmail() *SendWelcomeEmail {
    return &SendWelcomeEmail{}
}

// Handle handles the event
func (l *SendWelcomeEmail) Handle(event events.Event) error {
    // Add your event handling logic here
    fmt.Printf("Handling event: %s\n", event.GetName())
    return nil
}
```

### Queue Jobs

Generate background jobs:

```bash
go run . make job ProcessOrder
```

Generated job (`app/jobs/ProcessOrderJob.go`):

```go
package jobs

import (
    "fmt"
    "hertzframe/framework/queue"
)

// ProcessOrderJob handles ProcessOrder processing in the background
type ProcessOrderJob struct {
    *queue.BaseJob
    OrderID uint `json:"order_id"`
}

// NewProcessOrderJob creates a new ProcessOrder job
func NewProcessOrderJob(orderID uint) *ProcessOrderJob {
    return &ProcessOrderJob{
        BaseJob: queue.NewBaseJob("ProcessOrderJob", "default"),
        OrderID: orderID,
    }
}

// Handle processes the ProcessOrder job
func (job *ProcessOrderJob) Handle() error {
    fmt.Printf("Processing order %d...\n", job.OrderID)
    
    // Add your job processing logic here
    // Example:
    // - Update order status
    // - Send notifications
    // - Process payments
    // - Generate invoices
    
    fmt.Printf("Order %d processed successfully\n", job.OrderID)
    return nil
}
```

### SQL to Model Conversion

Convert SQL schema to GORM models and migrations:

```bash
# Convert SQL statement to model and migration
go run . sql2mod "CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(100), email VARCHAR(100) UNIQUE)"

# Convert SQL from file to model and migration
go run . sql2mod database/schema/users.sql

# With custom model name
go run . sql2mod -m User "CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(100), email VARCHAR(100) UNIQUE)"

# With custom table name
go run . sql2mod -t user_table database/schema/users.sql

# With both custom model and table names
go run . sql2mod -m User -t user_table database/schema/users.sql

# Generate only model (skip migration)
go run . sql2mod --no-migration "CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(100))"

# Generate only migration (skip model)
go run . sql2mod --no-model "CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(100))"
```

Generated model (`app/models/Users.go`):

```go
package models

import (
    "time"
)

// Users represents the Users model
type Users struct {
    Id        int       `gorm:"primaryKey"`
    Name      string
    Email     string    `gorm:"unique"`
    CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
    UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName returns the table name for the Users model
func (Users) TableName() string {
    return "users"
}
```

Generated migration (`database/migrations/[timestamp]_create_users_table.go`):

```go
package migrations

import (
    "gorm.io/gorm"
    "hertzframe/app/models"
)

// Up_Users creates the users table
func Up_Users(db *gorm.DB) error {
    return db.AutoMigrate(&models.Users{})
}

// Down_Users drops the users table
func Down_Users(db *gorm.DB) error {
    return db.Migrator().DropTable("users")
}
```

Advanced example with complex SQL:

```bash
go run . sql2mod "CREATE TABLE products (
    id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(255) NOT NULL,
    price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    category_id INT,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (category_id) REFERENCES categories(id),
    INDEX idx_category (category_id),
    UNIQUE KEY unique_name (name)
)"
```

Generated model (`app/models/Products.go`):

```go
package models

import (
    "time"
)

// Products represents the Products model
type Products struct {
    Id          int       `gorm:"primaryKey;autoIncrement"`
    Name        string    `gorm:"not null;unique"`
    Price       float64   `gorm:"not null;default:0.00"`
    CategoryId  int       `gorm:"index"`
    Description string
    IsActive    bool      `gorm:"default:true"`
    CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
    UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName returns the table name for the Products model
func (Products) TableName() string {
    return "products"
}
```

Generated migration (`database/migrations/[timestamp]_create_products_table.go`):

```go
package migrations

import (
    "gorm.io/gorm"
    "hertzframe/app/models"
)

// Up_Products creates the products table
func Up_Products(db *gorm.DB) error {
    return db.AutoMigrate(&models.Products{})
}

// Down_Products drops the products table
func Down_Products(db *gorm.DB) error {
    return db.Migrator().DropTable("products")
}
```

## Database Management

### Migrations

Run database migrations:

```bash
# Run all pending migrations
go run . migrate

# Check migration status
go run . migrate:status  # (if implemented)

# Rollback last migration batch
go run . migrate:rollback

# Rollback specific number of batches
go run . migrate:rollback --step=2
```

### Seeders

Populate database with test data:

```bash
# Run all seeders
go run . db:seed

# Run specific seeder
go run . db:seed UserSeeder

# Run multiple seeders
go run . db:seed UserSeeder PostSeeder
```

## Queue Management

### Starting Workers

Process queued jobs in the background:

```bash
# Start default queue worker
go run . queue:work

# Process specific queue with custom concurrency
go run . queue:work high --concurrency=5

# Process with timeout
go run . queue:work --timeout=300
```

### Managing Failed Jobs

Handle failed job processing:

```bash
# List all failed jobs
go run . queue:failed

# Retry specific failed job
go run . queue:retry 12345

# Retry all failed jobs
go run . queue:retry all

# Clear all failed jobs
go run . queue:flush
```

## Custom Commands

### Adding Custom Commands

You can extend Artisan with custom commands by modifying the kernel:

```go
// framework/artisan/kernel.go
func (k *Kernel) registerCommands() {
    // ... existing commands
    
    // Add custom commands
    k.addCustomCommands()
}

func (k *Kernel) addCustomCommands() {
    // Custom command example
    k.rootCmd.AddCommand(&cobra.Command{
        Use:   "app:update-cache",
        Short: "Update application cache",
        Run: func(cmd *cobra.Command, args []string) {
            updateApplicationCache()
        },
    })
}

func updateApplicationCache() {
    fmt.Println("Updating application cache...")
    // Your custom logic here
    fmt.Println("Cache updated successfully!")
}
```

### Command Template

Here's a template for creating custom commands:

```go
func customCommand(name string) {
    fmt.Printf("Executing custom command: %s\n", name)
    
    // Your command logic here
    // Examples:
    // - Clear caches
    // - Generate reports
    // - Sync external data
    // - Maintenance tasks
    
    fmt.Println("Command completed successfully!")
}
```

## Building Artisan Binary

For production use, you can build a standalone Artisan binary:

```bash
# Build artisan binary
go build -o artisan .

# Use the binary
./artisan serve
./artisan make controller UserController
./artisan migrate
```

## Command Options and Flags

### Common Flags

Most commands support common flags:

```bash
# Verbose output
go run . migrate --verbose

# Dry run (preview without executing)
go run . migrate --dry-run

# Force execution (skip confirmations)
go run . migrate:rollback --force

# Environment specific
go run . --env=production migrate
```

### Help System

Get help for any command:

```bash
# General help
go run . --help
go run . help

# Command-specific help
go run . make --help
go run . migrate --help
go run . queue:work --help
```

## Best Practices

### 1. Code Generation

- Use descriptive names for generated components
- Follow Go naming conventions (PascalCase for public, camelCase for private)
- Organize generated files in appropriate directories
- Review and customize generated code for your specific needs

### 2. Database Migrations

- Create migrations for all schema changes
- Use descriptive migration names
- Test migrations on development data first
- Always create rollback logic

### 3. Queue Management

- Monitor queue workers in production
- Set appropriate timeouts for long-running jobs
- Implement proper error handling in jobs
- Use different queues for different job types

### 4. Development Workflow

```bash
# Typical development workflow
go run . make model User
go run . make migration CreateUsersTable
go run . make controller UserController
go run . make factory UserFactory
go run . make seeder UserSeeder

# Run migration and seed data
go run . migrate
go run . db:seed UserSeeder

# Start development server
go run . serve
```

## Troubleshooting

### Common Issues

**Command Not Found**
- Ensure you're in the project root directory
- Check that `main.go` exists and is properly configured
- Verify Go modules are properly initialized

**Migration Errors**
- Check database connection settings
- Verify model definitions are correct
- Ensure proper database permissions

**Code Generation Issues**
- Check file permissions in target directories
- Verify directory structure exists
- Ensure no naming conflicts with existing files

### Debug Mode

Enable verbose output for debugging:

```bash
# Verbose mode
go run . --verbose migrate
go run . --debug queue:work
```

### Log Output

Commands log their activities:

```
2024/01/01 10:00:00 Booting service providers...
2024/01/01 10:00:00 Running migration: CreateUsersTable
2024/01/01 10:00:00 Migration completed successfully
```

Monitor logs for troubleshooting command execution issues.