# Architecture

HertzFrame follows a layered, modular architecture inspired by Laravel, built on top of CloudWeGo's high-performance Hertz HTTP framework. This document explains the architectural decisions, design patterns, and component interactions.

## System Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                    HertzFrame Application                    │
├─────────────────────────────────────────────────────────────┤
│                       HTTP Layer                            │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   Routing   │  │ Middleware  │  │    Controllers      │  │
│  │   System    │  │  Pipeline   │  │   & Validation      │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                    Application Layer                        │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   Models    │  │   Events    │  │      Queue Jobs     │  │
│  │ & Factories │  │ & Listeners │  │   & Processing      │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                    Framework Core                           │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │Config System│  │  Container  │  │  Service Providers  │  │
│  │ & .env Mgmt │  │ & DI System │  │   & Bootstrapping   │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                    Data Layer                               │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │GORM ORM     │  │  Database   │  │     Migrations      │  │
│  │Integration  │  │ Connections │  │    & Seeders        │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                Infrastructure Layer                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │ Event Bus   │  │Queue System │  │   Logging System    │  │
│  │ & Dispatch  │  │& Job Workers│  │  & Multi-Channel    │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

## Architectural Principles

### 1. **Separation of Concerns**
Each layer has a specific responsibility:
- **HTTP Layer**: Request/response handling, routing, middleware
- **Application Layer**: Business logic, domain models, event handling
- **Framework Core**: Infrastructure services, configuration, DI
- **Data Layer**: Database operations, migrations, data persistence
- **Infrastructure**: Cross-cutting concerns like logging, queuing

### 2. **Dependency Inversion**
- High-level modules don't depend on low-level modules
- Both depend on abstractions (interfaces)
- Service providers manage dependencies

### 3. **Single Responsibility**
- Each component has one reason to change
- Clear boundaries between different concerns
- Modular design enables easy testing and maintenance

### 4. **Convention over Configuration**
- Sensible defaults reduce configuration overhead
- Standard directory structure and naming conventions
- Laravel-inspired patterns for familiarity

## Core Design Patterns

### 1. Service Provider Pattern

Service providers are responsible for registering and booting services:

```go
type ServiceProvider interface {
    Register() error
    Boot() error
}

// Example: Database Service Provider
type DatabaseServiceProvider struct {
    config *config.Config
}

func (p *DatabaseServiceProvider) Register() error {
    // Register database connections in container
    return nil
}

func (p *DatabaseServiceProvider) Boot() error {
    // Initialize database connections
    // Run auto-migrations if enabled
    return nil
}
```

**Benefits:**
- Modular service initialization
- Clear dependency management
- Easy to extend with custom providers

### 2. Facade Pattern

Facades provide static-like interface to complex subsystems:

```go
// framework/config/facade.go
func GetString(key string) string {
    return GetInstance().GetString(key)
}

func Env(args ...string) string {
    return GetInstance().Env(args...)
}

// Usage
appName := config.GetString("app.name")
dbHost := config.Env("DB_HOST", "localhost")
```

**Benefits:**
- Clean, expressive API
- Global access to services
- Thread-safe singleton management

### 3. Repository Pattern (via GORM)

Data access abstraction through model methods:

```go
type User struct {
    ID    uint   `gorm:"primaryKey"`
    Name  string `gorm:"size:255;not null"`
    Email string `gorm:"size:255;not null;unique"`
}

func (u *User) Create() error {
    return database.GetDB().Create(u).Error
}

func (u *User) FindByID(id uint) error {
    return database.GetDB().First(u, id).Error
}
```

**Benefits:**
- Encapsulated data access logic
- Testable database operations
- Consistent error handling

### 4. Middleware Pipeline Pattern

Request processing through middleware chain:

```go
type Middleware interface {
    Handle(ctx context.Context, c *app.RequestContext)
}

// Middleware execution
router.Use(
    middleware.CORS(),
    middleware.Logging(),
    middleware.Auth(),
)
```

**Benefits:**
- Flexible request processing
- Cross-cutting concern separation
- Reusable middleware components

### 5. Event-Driven Architecture

Decoupled communication through events:

```go
// Dispatch event
events.Dispatch(events.NewUserRegistered(user.ID, user.Email))

// Handle event
type SendWelcomeEmail struct{}

func (l *SendWelcomeEmail) Handle(event events.Event) error {
    // Send welcome email logic
    return nil
}
```

**Benefits:**
- Loose coupling between components
- Easy to add new functionality
- Asynchronous processing capability

## Component Interactions

### 1. Application Lifecycle

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│Application  │    │Service      │    │HTTP         │
│Bootstrap    │───▶│Providers    │───▶│Server       │
│             │    │Registration │    │Start        │
└─────────────┘    └─────────────┘    └─────────────┘
       │                  │                  │
       ▼                  ▼                  ▼
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│Load Config  │    │Boot         │    │Accept       │
│& Environment│    │Services     │    │Requests     │
└─────────────┘    └─────────────┘    └─────────────┘
```

### 2. Request Lifecycle

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│HTTP Request │───▶│Router       │───▶│Middleware   │
│             │    │Resolution   │    │Pipeline     │
└─────────────┘    └─────────────┘    └─────────────┘
                          │                  │
                          ▼                  ▼
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│HTTP Response│◀───│Controller   │◀───│Validation   │
│             │    │Action       │    │& Auth       │
└─────────────┘    └─────────────┘    └─────────────┘
```

### 3. Service Provider Boot Sequence

```go
// Bootstrap sequence
func (app *Application) registerProviders() {
    // 1. Register all providers
    providers := []ServiceProvider{
        NewContainerServiceProvider(),
        NewConfigServiceProvider(),
        NewDatabaseServiceProvider(),
        NewMiddlewareServiceProvider(),
        NewLoggingServiceProvider(),
        NewEventServiceProvider(),
        NewQueueServiceProvider(),
    }
    
    for _, provider := range providers {
        app.providers.Register(provider)
    }
    
    // 2. Boot all providers (after registration completes)
    app.providers.Boot()
}
```

## Directory Structure and Organization

### Framework Core (`framework/`)

```
framework/
├── artisan/           # CLI command system
├── config/            # Configuration management
├── container/         # Dependency injection
├── controllers/       # Base controller classes
├── database/          # Database abstraction layer
├── events/           # Event system
├── http/             # HTTP kernel
├── logging/          # Logging system
├── middleware/       # Middleware registry
├── providers/        # Service providers
├── queue/            # Queue system
├── routing/          # HTTP routing
└── validation/       # Request validation
```

### Application Layer (`app/`)

```
app/
├── events/           # Application events
├── http/
│   ├── controllers/  # HTTP controllers
│   └── middleware/   # Custom middleware
├── jobs/             # Queue jobs
├── listeners/        # Event listeners
└── models/           # Data models
```

### Infrastructure

```
bootstrap/            # Application bootstrap
config/              # Configuration files
database/
├── factories/       # Model factories
├── migrations/      # Database migrations
└── seeders/         # Database seeders
routes/              # Route definitions
storage/             # Storage directory
├── logs/            # Log files
└── cache/           # Cache files (if file-based)
```

## Technology Integration

### CloudWeGo Hertz Integration

```go
// HTTP server initialization
func (app *Application) initializeServer() {
    app.server = server.Default(
        server.WithHostPorts(
            app.config.GetString("app.host") + ":" + 
            app.config.GetString("app.port"),
        ),
    )
    
    // Configure with custom options
    app.server.Use(
        // Global middleware
        middleware.Recovery(),
        middleware.Logger(),
    )
}
```

### GORM Integration

```go
// Database connection management
func Initialize() {
    dbConfig := config.GetStringMap("database.connections." + 
                                   config.GetString("database.default"))
    
    switch dbConfig["driver"] {
    case "sqlite":
        db, err = gorm.Open(sqlite.Open(dbConfig["database"].(string)))
    case "mysql":
        dsn := buildMySQLDSN(dbConfig)
        db, err = gorm.Open(mysql.Open(dsn))
    case "postgres":
        dsn := buildPostgresDSN(dbConfig)
        db, err = gorm.Open(postgres.Open(dsn))
    }
}
```

### Cobra CLI Integration

```go
// Artisan command system
type Kernel struct {
    rootCmd     *cobra.Command
    application *bootstrap.Application
}

func (k *Kernel) registerCommands() {
    k.addMakeCommands()
    k.addDatabaseCommands()
    k.addQueueCommands()
    k.addServerCommands()
}
```

## Scalability Considerations

### 1. **Horizontal Scaling**
- Stateless application design
- Session data in external stores (Redis, database)
- Queue workers can run on separate instances

### 2. **Performance Optimization**
- Connection pooling for databases
- Middleware pipeline optimization
- Configuration caching
- Asset optimization

### 3. **Resource Management**
- Graceful shutdown handling
- Connection lifecycle management
- Memory usage optimization
- Goroutine pool management

## Configuration Architecture

### Environment-Based Configuration

```
Configuration Hierarchy:
1. System Environment Variables (highest priority)
2. Environment-specific .env files (.env.local, .env.production)
3. Default .env file
4. YAML configuration files
5. Framework defaults (lowest priority)
```

### Configuration Loading Process

```go
func Load() *Config {
    // 1. Load environment files
    loadEnvFile()
    
    // 2. Initialize Viper
    v := viper.New()
    v.SetConfigName("app")
    v.SetConfigType("yaml")
    v.AddConfigPath("./config")
    
    // 3. Set defaults with environment override
    setDefaults(v)
    
    // 4. Enable automatic environment variable binding
    v.AutomaticEnv()
    v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    
    // 5. Read configuration file
    v.ReadInConfig()
    
    return &Config{Viper: v}
}
```

## Error Handling Strategy

### 1. **Panic Recovery**
- HTTP middleware recovers from panics
- Graceful error responses
- Error logging and notification

### 2. **Error Propagation**
- Consistent error interfaces
- Context-aware error handling
- Structured error responses

### 3. **Logging Integration**
- Automatic error logging
- Structured log formats
- Multiple log channels

## Testing Architecture

### 1. **Unit Testing**
- Individual component testing
- Mock dependencies
- Isolated test environment

### 2. **Integration Testing**
- Database integration tests
- HTTP endpoint testing
- Service provider testing

### 3. **Test Database**
- In-memory SQLite for tests
- Test-specific configurations
- Database transaction rollback

## Security Considerations

### 1. **Request Validation**
- Struct-based validation rules
- Input sanitization
- SQL injection prevention (via GORM)

### 2. **Middleware Security**
- CORS handling
- Authentication middleware
- Rate limiting capabilities

### 3. **Configuration Security**
- Environment variable for secrets
- .env files excluded from version control
- Production secret management

## Deployment Architecture

### 1. **Development**
- Hot reload support
- Debug mode enabled
- SQLite database
- File-based logging

### 2. **Production**
- Compiled binary
- External database (MySQL/PostgreSQL)
- Redis for caching/sessions
- Structured logging

### 3. **Container Deployment**
- Docker support
- Environment-based configuration
- Health check endpoints
- Graceful shutdown

## Monitoring and Observability

### 1. **Logging**
- Multi-channel logging system
- Structured log formats
- Log rotation and retention

### 2. **Metrics**
- HTTP request metrics
- Database query performance
- Queue job processing stats

### 3. **Health Checks**
- Application health endpoints
- Database connectivity checks
- External service monitoring

This architecture provides a solid foundation for building scalable, maintainable web applications while maintaining the familiar patterns that Laravel developers expect.