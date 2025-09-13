# API Reference

This document provides a comprehensive reference for HertzFrame's APIs, interfaces, and components.

## Core Framework APIs

### Configuration API

#### config Package

**Global Configuration Access:**

```go
import "hertzframe/framework/config"

// String values
func GetString(key string) string
func GetStringWithDefault(key string, defaultValue string) string

// Integer values  
func GetInt(key string) int
func GetIntWithDefault(key string, defaultValue int) int

// Boolean values
func GetBool(key string) bool
func GetBoolWithDefault(key string, defaultValue bool) bool

// Complex types
func GetStringMap(key string) map[string]interface{}
func GetStringMapString(key string) map[string]string
func GetStringSlice(key string) []string

// Generic getter
func Get(key string) interface{}
func GetWithDefault(key string, defaultValue interface{}) interface{}

// Configuration checks
func IsSet(key string) bool

// Runtime configuration
func Set(key string, value interface{})
```

**Environment Variable Access (Goravel-compatible):**

```go
// Application environment
func Env() string                    // Returns app environment ("local", "production")
func IsLocal() bool                  // Check if environment is "local"
func IsProduction() bool             // Check if environment is "production"
func Debug() bool                    // Check if debug mode is enabled

// Environment variables with defaults
func Env(key string, defaultValue ...string) string
func EnvVar(key string, defaultValue ...string) string
```

**Configuration Instance:**

```go
type Config struct {
    *viper.Viper
}

// Instance methods
func (c *Config) Env(args ...string) string
func (c *Config) EnvVar(key string, defaultValue ...string) string
func (c *Config) GetDatabaseConnection(name string) map[string]interface{}
func (c *Config) IsLocal() bool
func (c *Config) IsProduction() bool
func (c *Config) Debug() bool
```

### Routing API

#### routing Package

**Router Interface:**

```go
type Router struct {
    engine     *route.Engine
    httpKernel *http.Kernel
}

// HTTP methods
func (r *Router) GET(path string, handlers ...HandlerFunc) *Router
func (r *Router) POST(path string, handlers ...HandlerFunc) *Router
func (r *Router) PUT(path string, handlers ...HandlerFunc) *Router
func (r *Router) DELETE(path string, handlers ...HandlerFunc) *Router
func (r *Router) PATCH(path string, handlers ...HandlerFunc) *Router
func (r *Router) HEAD(path string, handlers ...HandlerFunc) *Router
func (r *Router) OPTIONS(path string, handlers ...HandlerFunc) *Router
func (r *Router) ANY(path string, handlers ...HandlerFunc) *Router

// Route groups
func (r *Router) Group(prefix string) *RouterGroup
func (r *Router) Use(middleware ...MiddlewareFunc) *Router
```

**RouterGroup Interface:**

```go
type RouterGroup struct {
    router     *Router
    prefix     string
    middleware []MiddlewareFunc
}

// HTTP methods (same as Router)
func (rg *RouterGroup) GET(path string, handlers ...HandlerFunc) *RouterGroup
func (rg *RouterGroup) POST(path string, handlers ...HandlerFunc) *RouterGroup
// ... other HTTP methods

// Nested groups and middleware
func (rg *RouterGroup) Group(prefix string) *RouterGroup
func (rg *RouterGroup) Use(middleware ...MiddlewareFunc) *RouterGroup
```

**Handler Function Types:**

```go
type HandlerFunc func(ctx context.Context, c *app.RequestContext)
type MiddlewareFunc func(ctx context.Context, c *app.RequestContext)
```

### Database API

#### database Package

**Database Connection:**

```go
// Global database access
func Initialize() error
func GetDB() *gorm.DB
func Close() error

// Connection management
func GetConnection(name string) (*gorm.DB, error)
func SetConnection(name string, db *gorm.DB)
```

**Facade Interface:**

```go
// Direct GORM access
func DB() *gorm.DB
func Connection(name string) *gorm.DB

// Query builders
func Table(name string) *gorm.DB
func Model(value interface{}) *gorm.DB
func Select(query interface{}, args ...interface{}) *gorm.DB
func Where(query interface{}, args ...interface{}) *gorm.DB
func Create(value interface{}) *gorm.DB
func Save(value interface{}) *gorm.DB
func Update(column string, value interface{}) *gorm.DB
func Delete(value interface{}, conds ...interface{}) *gorm.DB
func Find(dest interface{}, conds ...interface{}) *gorm.DB
func First(dest interface{}, conds ...interface{}) *gorm.DB
```

### Event System API

#### events Package

**Event Interface:**

```go
type Event interface {
    GetName() string
    GetData() map[string]interface{}
}

// Base event implementation
type BaseEvent struct {
    Name      string                 `json:"name"`
    Timestamp int64                  `json:"timestamp"`
    Data      map[string]interface{} `json:"data"`
}
```

**Event Dispatcher:**

```go
// Event dispatch
func Dispatch(event Event) error
func DispatchAsync(event Event) error

// Event listening
func Listen(eventName string, listener Listener) error
func Subscribe(subscriber Subscriber) error
```

**Listener Interface:**

```go
type Listener interface {
    Handle(event Event) error
}

type Subscriber interface {
    Subscribe() map[string][]string
}
```

**System Events:**

```go
const (
    ApplicationStarted  = "application.started"
    ApplicationStopping = "application.stopping"
    RequestReceived     = "request.received"
    ResponseSent        = "response.sent"
    DatabaseConnected   = "database.connected"
    QueueJobProcessed   = "queue.job.processed"
    QueueJobFailed      = "queue.job.failed"
)

// System event creation
func NewSystemEvent(name, level, message string) Event
```

### Queue System API

#### queue Package

**Job Interface:**

```go
type Job interface {
    Handle() error
    GetID() string
    GetQueue() string
    GetPayload() []byte
    GetAttempts() int
    SetAttempts(int)
    GetMaxTries() int
    Failed(error) error
}

// Base job implementation
type BaseJob struct {
    ID       string `json:"id"`
    Queue    string `json:"queue"`
    Attempts int    `json:"attempts"`
    MaxTries int    `json:"max_tries"`
}
```

**Queue Driver Interface:**

```go
type Driver interface {
    Push(job Job) error
    Pop(queue string) (Job, error)
    Size(queue string) int
    Clear(queue string) error
    Failed() ([]Job, error)
    Retry(jobID string) error
    Forget(jobID string) error
}
```

**Queue Manager:**

```go
// Global queue access
func Initialize() error
func Push(job Job) error
func PushOn(queue string, job Job) error
func Later(delay time.Duration, job Job) error
func LaterOn(queue string, delay time.Duration, job Job) error

// Worker management
func StartWorker(queue string, concurrency int) *Worker
func StopWorker(workerID string) error
```

**Worker Interface:**

```go
type Worker struct {
    ID          string
    Queue       string
    Driver      Driver
    Concurrency int
    running     bool
    stopChan    chan bool
}

func (w *Worker) Start() error
func (w *Worker) Stop() error
func (w *Worker) IsRunning() bool
```

### Logging API

#### logging Package

**Logger Interface:**

```go
type Logger interface {
    Debug(args ...interface{})
    Debugf(format string, args ...interface{})
    Info(args ...interface{})
    Infof(format string, args ...interface{})
    Warning(args ...interface{})
    Warningf(format string, args ...interface{})
    Error(args ...interface{})
    Errorf(format string, args ...interface{})
    Critical(args ...interface{})
    Criticalf(format string, args ...interface{})
}

// Global logger access
func Debug(args ...interface{})
func Info(args ...interface{})
func Warning(args ...interface{})
func Error(args ...interface{})
func Critical(args ...interface{})

// Formatted logging
func Debugf(format string, args ...interface{})
func Infof(format string, args ...interface{})
func Warningf(format string, args ...interface{})
func Errorf(format string, args ...interface{})
func Criticalf(format string, args ...interface{})

// Channel access
func Channel(name string) Logger
```

**Log Levels:**

```go
const (
    DEBUG    = "debug"
    INFO     = "info"
    WARNING  = "warning"
    ERROR    = "error"
    CRITICAL = "critical"
)
```

### Validation API

#### validation Package

**Validator Interface:**

```go
type Validator interface {
    Validate(data interface{}) error
    ValidateStruct(s interface{}) error
    ValidateField(field interface{}, tag string) error
}

// Global validation
func Validate(data interface{}) error
func ValidateStruct(s interface{}) error
func ValidateRequest(c *app.RequestContext, rules interface{}) error
```

**Validation Rules:**

```go
// Common validation tags
const (
    Required = "required"
    Email    = "email"
    Min      = "min"
    Max      = "max"
    Len      = "len"
    Numeric  = "numeric"
    Alpha    = "alpha"
    AlphaNum = "alphanum"
    URL      = "url"
    UUID     = "uuid"
)

// Custom validation
func RegisterValidation(tag string, fn validator.Func) error
```

### Middleware API

#### middleware Package

**Middleware Interface:**

```go
type Middleware interface {
    Handle(ctx context.Context, c *app.RequestContext)
}

// Base middleware
type BaseMiddleware struct{}

func (m *BaseMiddleware) Handle(ctx context.Context, c *app.RequestContext) {
    c.Next(ctx)
}
```

**Built-in Middleware:**

```go
// CORS middleware
func CORS() MiddlewareFunc
func CORSWithConfig(config CORSConfig) MiddlewareFunc

// Logging middleware
func Logger() MiddlewareFunc
func LoggerWithConfig(config LoggerConfig) MiddlewareFunc

// Recovery middleware
func Recovery() MiddlewareFunc
func RecoveryWithConfig(config RecoveryConfig) MiddlewareFunc

// Authentication middleware
func Auth() MiddlewareFunc
func AuthWithConfig(config AuthConfig) MiddlewareFunc
```

### Container API

#### container Package

**Container Interface:**

```go
type Container interface {
    Bind(abstract string, concrete interface{}) error
    BindSingleton(abstract string, concrete interface{}) error
    Resolve(abstract string) (interface{}, error)
    ResolveType(t reflect.Type) (interface{}, error)
    Has(abstract string) bool
    Flush()
}

// Global container access
func Bind(abstract string, concrete interface{}) error
func BindSingleton(abstract string, concrete interface{}) error
func Resolve(abstract string) (interface{}, error)
func Make(abstract string) (interface{}, error)
```

## HTTP Layer APIs

### Controllers

#### controllers Package

**Base Controller:**

```go
type BaseController struct{}

// Response helpers
func (bc *BaseController) JSON(c *app.RequestContext, statusCode int, data interface{})
func (bc *BaseController) Success(c *app.RequestContext, data interface{})
func (bc *BaseController) Error(c *app.RequestContext, statusCode int, message string)
func (bc *BaseController) ValidationError(c *app.RequestContext, errors map[string]string)

// Request helpers
func (bc *BaseController) GetParam(c *app.RequestContext, key string) string
func (bc *BaseController) GetQuery(c *app.RequestContext, key string) string
func (bc *BaseController) GetHeader(c *app.RequestContext, key string) string
func (bc *BaseController) BindJSON(c *app.RequestContext, obj interface{}) error
```

**Resource Controller Pattern:**

```go
type ResourceController interface {
    Index(ctx context.Context, c *app.RequestContext)   // GET /resource
    Show(ctx context.Context, c *app.RequestContext)    // GET /resource/:id
    Store(ctx context.Context, c *app.RequestContext)   // POST /resource
    Update(ctx context.Context, c *app.RequestContext)  // PUT /resource/:id
    Destroy(ctx context.Context, c *app.RequestContext) // DELETE /resource/:id
}
```

### Request Context API

**Hertz RequestContext Methods:**

```go
// Parameters
func (c *RequestContext) Param(key string) string
func (c *RequestContext) Query(key string) string
func (c *RequestContext) DefaultQuery(key, defaultValue string) string
func (c *RequestContext) GetQuery(key string) (string, bool)

// Headers
func (c *RequestContext) GetHeader(key string) []byte
func (c *RequestContext) GetHeaders(key string) []string
func (c *RequestContext) Header(key, value string)

// Body
func (c *RequestContext) Body() []byte
func (c *RequestContext) BindJSON(obj interface{}) error
func (c *RequestContext) BindForm(obj interface{}) error

// Response
func (c *RequestContext) JSON(code int, obj interface{})
func (c *RequestContext) String(code int, format string, values ...interface{})
func (c *RequestContext) Status(code int)
func (c *RequestContext) Redirect(code int, location []byte)

// Middleware flow
func (c *RequestContext) Next(ctx context.Context)
func (c *RequestContext) Abort()
func (c *RequestContext) IsAborted() bool

// Context data
func (c *RequestContext) Set(key string, value interface{})
func (c *RequestContext) Get(key string) (interface{}, bool)
func (c *RequestContext) MustGet(key string) interface{}
```

## CLI (Artisan) API

### Command Registration

```go
// Artisan kernel
type Kernel struct {
    rootCmd     *cobra.Command
    application *bootstrap.Application
}

// Command registration
func (k *Kernel) AddCommand(cmd *cobra.Command)
func (k *Kernel) Handle(args []string)

// Custom command creation
func NewCommand(use, short string, run func(*cobra.Command, []string)) *cobra.Command
```

### Available Commands

**Make Commands:**
```bash
make controller [name]    # Generate controller
make model [name]         # Generate model
make middleware [name]    # Generate middleware
make migration [name]     # Generate migration
make factory [name]       # Generate factory
make seeder [name]        # Generate seeder
make event [name]         # Generate event
make listener [name]      # Generate listener
make job [name]           # Generate job
```

**Database Commands:**
```bash
migrate                   # Run migrations
migrate:rollback         # Rollback migrations
db:seed [seeder]         # Run seeders
```

**Queue Commands:**
```bash
queue:work [queue]       # Start queue worker
queue:failed             # List failed jobs
queue:retry [id]         # Retry failed job
queue:flush              # Clear failed jobs
```

**Server Commands:**
```bash
serve                    # Start development server
```

**Environment Commands:**
```bash
env:example             # Copy .env.example to .env
```

## Service Provider API

### ServiceProvider Interface

```go
type ServiceProvider interface {
    Register() error
    Boot() error
}

// Base service provider
type BaseServiceProvider struct {
    config *config.Config
}

func (p *BaseServiceProvider) Register() error {
    // Register services in container
    return nil
}

func (p *BaseServiceProvider) Boot() error {
    // Boot services after all registration
    return nil
}
```

### ServiceProviderManager

```go
type ServiceProviderManager struct {
    providers []ServiceProvider
    booted    bool
}

func (m *ServiceProviderManager) Register(provider ServiceProvider) error
func (m *ServiceProviderManager) Boot() error
func (m *ServiceProviderManager) GetProviders() []ServiceProvider
```

## Data Model APIs

### GORM Integration

**Model Definition:**

```go
type Model struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Custom model example
type User struct {
    Model
    Name     string `gorm:"size:255;not null" json:"name" validate:"required"`
    Email    string `gorm:"size:255;not null;unique" json:"email" validate:"required,email"`
    Password string `gorm:"size:255;not null" json:"-" validate:"required,min=8"`
}

// Model methods
func (u *User) TableName() string { return "users" }
func (u *User) BeforeCreate(tx *gorm.DB) error { /* ... */ }
func (u *User) AfterCreate(tx *gorm.DB) error { /* ... */ }
```

### Factory API

```go
type Factory interface {
    Make() []interface{}
    Create() ([]interface{}, error)
    Count(int) Factory
}

// Factory implementation
type UserFactory struct {
    count int
}

func (f *UserFactory) Count(count int) *UserFactory {
    f.count = count
    return f
}

func (f *UserFactory) Make() []User {
    // Generate fake data
}

func (f *UserFactory) Create() ([]User, error) {
    // Create and save to database
}
```

## HTTP Response Formats

### JSON API Responses

**Success Response:**
```json
{
    "status": "success",
    "data": {
        "id": 1,
        "name": "John Doe",
        "email": "john@example.com"
    },
    "meta": {
        "timestamp": "2024-01-01T12:00:00Z"
    }
}
```

**Error Response:**
```json
{
    "status": "error",
    "error": {
        "code": 400,
        "message": "Validation failed",
        "details": {
            "name": ["The name field is required"],
            "email": ["The email format is invalid"]
        }
    }
}
```

**Paginated Response:**
```json
{
    "status": "success",
    "data": [...],
    "pagination": {
        "current_page": 1,
        "per_page": 15,
        "total": 100,
        "last_page": 7,
        "from": 1,
        "to": 15
    }
}
```

## Environment Variables

### Application Configuration

```env
# Application
APP_NAME=HertzFrame
APP_ENV=local
APP_DEBUG=true
APP_HOST=127.0.0.1
APP_PORT=8888
APP_TIMEZONE=UTC
APP_URL=http://localhost:8888
APP_KEY=

# Database
DB_CONNECTION=sqlite
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=hertzframe.db
DB_USERNAME=
DB_PASSWORD=

# Redis
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Queue
QUEUE_CONNECTION=memory
QUEUE_DEFAULT=default

# Cache
CACHE_DRIVER=memory
CACHE_PREFIX=hertzframe_cache

# Logging
LOG_CHANNEL=daily
LOG_LEVEL=debug
LOG_DAYS=14

# Mail
MAIL_MAILER=smtp
MAIL_HOST=smtp.mailtrap.io
MAIL_PORT=2525
MAIL_USERNAME=
MAIL_PASSWORD=
MAIL_ENCRYPTION=tls
MAIL_FROM_ADDRESS=hello@example.com
MAIL_FROM_NAME=${APP_NAME}

# JWT
JWT_SECRET=
JWT_TTL=60
JWT_REFRESH_TTL=20160
```

## Error Types

### Framework Errors

```go
// Configuration errors
type ConfigError struct {
    Key   string
    Cause error
}

// Database errors
type DatabaseError struct {
    Operation string
    Cause     error
}

// Validation errors
type ValidationError struct {
    Field   string
    Tag     string
    Message string
}

// Queue errors
type QueueError struct {
    JobID string
    Cause error
}
```

### HTTP Status Codes

```go
const (
    StatusOK                  = 200
    StatusCreated            = 201
    StatusAccepted           = 202
    StatusNoContent          = 204
    StatusBadRequest         = 400
    StatusUnauthorized       = 401
    StatusForbidden          = 403
    StatusNotFound           = 404
    StatusMethodNotAllowed   = 405
    StatusConflict           = 409
    StatusUnprocessableEntity = 422
    StatusInternalServerError = 500
    StatusNotImplemented     = 501
    StatusBadGateway         = 502
    StatusServiceUnavailable = 503
)
```

This API reference provides comprehensive coverage of HertzFrame's interfaces and can be used as a quick reference for development.