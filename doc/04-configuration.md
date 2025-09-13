# Configuration

HertzFrame provides a comprehensive configuration system that follows Goravel's patterns, supporting environment variables, YAML configuration files, and runtime configuration management.

## Environment Variables (.env)

### Overview

HertzFrame uses `.env` files for environment-specific configuration, similar to Goravel and Laravel. The system automatically loads environment variables on application startup.

### Environment File Loading

The framework loads environment files in this priority order:

1. **Environment-specific file** (e.g., `.env.local`, `.env.production`)
2. **Default `.env` file**
3. **System environment variables** (highest priority)

```go
// Environment file loading logic
func loadEnvFile() {
    appEnv := os.Getenv("APP_ENV")
    if appEnv == "" {
        appEnv = "local"
    }

    // Load environment-specific file first
    envFile := ".env." + appEnv
    if _, err := os.Stat(envFile); err == nil {
        godotenv.Load(envFile)
    }

    // Load default .env file
    if _, err := os.Stat(".env"); err == nil {
        godotenv.Load()
    }
}
```

### .env.example Template

The framework provides a comprehensive `.env.example` template:

```env
# Application Configuration
APP_NAME=HertzFrame
APP_ENV=local
APP_KEY=
APP_DEBUG=true
APP_TIMEZONE=UTC
APP_URL=http://localhost:8888
APP_HOST=127.0.0.1
APP_PORT=8888

# Database Configuration
DB_CONNECTION=sqlite
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=hertzframe.db
DB_USERNAME=
DB_PASSWORD=

# Redis Configuration
REDIS_HOST=127.0.0.1
REDIS_PASSWORD=
REDIS_PORT=6379
REDIS_DB=0

# Queue Configuration
QUEUE_CONNECTION=memory
QUEUE_DEFAULT=default

# Cache Configuration
CACHE_DRIVER=memory
CACHE_PREFIX=hertzframe_cache

# Session Configuration
SESSION_DRIVER=file
SESSION_LIFETIME=120
SESSION_ENCRYPT=false

# Mail Configuration
MAIL_MAILER=smtp
MAIL_HOST=smtp.mailtrap.io
MAIL_PORT=2525
MAIL_USERNAME=
MAIL_PASSWORD=
MAIL_ENCRYPTION=tls
MAIL_FROM_ADDRESS="hello@example.com"
MAIL_FROM_NAME="${APP_NAME}"

# Logging Configuration  
LOG_CHANNEL=daily
LOG_LEVEL=debug
LOG_DAYS=14

# JWT Configuration
JWT_SECRET=
JWT_TTL=60
JWT_REFRESH_TTL=20160

# Third Party Services
AWS_ACCESS_KEY_ID=
AWS_SECRET_ACCESS_KEY=
AWS_DEFAULT_REGION=us-east-1
AWS_BUCKET=

PUSHER_APP_ID=
PUSHER_APP_KEY=
PUSHER_APP_SECRET=
PUSHER_HOST=
PUSHER_PORT=443
PUSHER_SCHEME=https
PUSHER_APP_CLUSTER=mt1
```

### Environment File Management

Create your `.env` file from the template:

```bash
# Using Artisan command (recommended)
go run . env:example

# Or manually copy
cp .env.example .env
```

## Accessing Configuration

### Goravel-Compatible API

HertzFrame provides the same configuration API as Goravel:

```go
import "hertzframe/framework/config"

// Get application environment
env := config.Env() // returns "local", "production", etc.

// Get environment variables with defaults (Goravel pattern)
appName := config.Env("APP_NAME", "HertzFrame")
dbHost := config.Env("DB_HOST", "localhost")
redisPort := config.Env("REDIS_PORT", "6379")

// Direct environment variable access
secretKey := config.EnvVar("JWT_SECRET", "default-secret")
```

### Configuration Values

Access structured configuration from YAML files:

```go
// String values
appName := config.GetString("app.name")
dbConnection := config.GetString("database.default")

// Integer values
port := config.GetInt("app.port")
dbPort := config.GetInt("database.connections.mysql.port")

// Boolean values
debug := config.GetBool("app.debug")
sessionEncrypt := config.GetBool("session.encrypt")

// Maps and slices
dbConfig := config.GetStringMap("database.connections.mysql")
logChannels := config.GetStringSlice("logging.channels")

// Check if key exists
if config.IsSet("jwt.secret") {
    // JWT is configured
}

// Get with interface{} return type
value := config.Get("custom.setting")
```

### Runtime Configuration

Set configuration values at runtime:

```go
// Set configuration values
config.Set("custom.runtime_setting", "value")
config.Set("app.current_user", userID)

// These persist for the application lifetime
```

## YAML Configuration Files

### Structure

Configuration files are stored in the `config/` directory using YAML format:

```yaml
# config/app.yaml
app:
  name: "HertzFrame"
  env: "local"
  debug: true
  host: "127.0.0.1"
  port: "8888"
  timezone: "UTC"
  url: "http://localhost:8888"
  key: ""

database:
  default: "sqlite"
  connections:
    sqlite:
      driver: "sqlite"
      database: "hertzframe.db"
    mysql:
      driver: "mysql"
      host: "127.0.0.1"
      port: "3306"
      database: "hertzframe"
      username: "root"
      password: ""
    postgres:
      driver: "postgres"
      host: "127.0.0.1"
      port: "5432"
      database: "hertzframe"
      username: "postgres"
      password: ""

redis:
  host: "127.0.0.1"
  port: "6379"
  password: ""
  database: "0"

queue:
  connection: "memory"
  default: "default"

cache:
  driver: "memory"
  prefix: "hertzframe_cache"

logging:
  default: "daily"
  channels:
    single:
      driver: "single"
      path: "storage/logs/hertzframe.log"
    daily:
      driver: "daily"
      path: "storage/logs/hertzframe.log"
      days: 14
    stack:
      driver: "stack"
      channels: ["single"]
  level: "debug"
  days: "14"
```

### Environment Variable Override

YAML configuration values can be overridden by environment variables:

```yaml
# config/app.yaml
app:
  name: "HertzFrame"  # Can be overridden by APP_NAME env var
  port: "8888"        # Can be overridden by APP_PORT env var
```

The framework automatically maps configuration keys to environment variables:
- `app.name` → `APP_NAME`
- `database.connections.mysql.host` → `DB_HOST`
- `redis.port` → `REDIS_PORT`

## Configuration Override Hierarchy

Configuration values are resolved in this order (highest to lowest priority):

1. **System Environment Variables**
2. **Environment-specific .env file** (`.env.local`, `.env.production`)
3. **Default .env file**
4. **YAML Configuration Files**
5. **Framework Defaults**

```go
// Example: Getting database host
// 1. Checks DB_HOST environment variable
// 2. Checks .env.local file for DB_HOST
// 3. Checks .env file for DB_HOST  
// 4. Checks config/app.yaml database.connections.mysql.host
// 5. Uses framework default "127.0.0.1"
dbHost := config.GetString("database.connections.mysql.host")
```

## Configuration Facade

### Global Access

The configuration system uses a facade pattern for global access:

```go
// framework/config/facade.go
import "hertzframe/framework/config"

// These functions are globally available
config.GetString("app.name")
config.GetInt("app.port")
config.GetBool("app.debug")
config.Env("APP_ENV", "local")
```

### Thread Safety

The configuration facade is thread-safe and uses read-write mutexes:

```go
var (
    instance *Config
    mutex    sync.RWMutex
    initialized bool
)

func GetInstance() *Config {
    if !initialized {
        mutex.Lock()
        if !initialized {
            instance = Load()
            initialized = true
        }
        mutex.Unlock()
    }

    mutex.RLock()
    defer mutex.RUnlock()
    return instance
}
```

## Configuration Inspection API

### Runtime Configuration Inspection

HertzFrame provides API endpoints for inspecting configuration:

```bash
# Get all configuration with examples
curl http://localhost:8888/api/v1/config

# Get specific configuration value
curl http://localhost:8888/api/v1/config/app.name
```

### Configuration Controller

The framework includes a configuration controller for debugging:

```go
// app/http/controllers/ConfigController.go
func (ctrl *ConfigController) Index(ctx context.Context, c *app.RequestContext) {
    // Demonstrate different access methods
    appName := config.GetString("app.name")
    appEnv := config.Env()
    appNameFromEnv := config.Env("APP_NAME", "DefaultApp")
    
    c.JSON(200, utils.H{
        "config": utils.H{
            "app_name": appName,
            "app_env": appEnv,
            "app_name_from_env": appNameFromEnv,
        },
        "env_examples": utils.H{
            "message": "These demonstrate Goravel-compatible Env() usage",
            "methods": []string{
                "config.Env() - returns app environment",
                "config.Env(key) - returns env var", 
                "config.Env(key, default) - returns env var with default",
            },
        },
    })
}
```

## Environment-Specific Configuration

### Development Environment

```env
# .env.local
APP_ENV=local
APP_DEBUG=true
APP_URL=http://localhost:8888

DB_CONNECTION=sqlite
DB_DATABASE=hertzframe.db

LOG_LEVEL=debug
LOG_CHANNEL=daily
```

### Production Environment

```env
# .env.production
APP_ENV=production
APP_DEBUG=false
APP_URL=https://your-domain.com

DB_CONNECTION=mysql
DB_HOST=prod-db-server
DB_DATABASE=hertzframe_prod
DB_USERNAME=prod_user
DB_PASSWORD=secure_password

LOG_LEVEL=error
LOG_CHANNEL=stack
```

### Testing Environment

```env
# .env.testing
APP_ENV=testing
APP_DEBUG=true

DB_CONNECTION=sqlite
DB_DATABASE=:memory:

QUEUE_CONNECTION=sync
CACHE_DRIVER=array
```

## Best Practices

### 1. Environment Variables

- Use environment variables for sensitive data (passwords, API keys)
- Provide sensible defaults in YAML configuration
- Never commit `.env` files to version control
- Keep `.env.example` updated with all required variables

### 2. Configuration Organization

```go
// Good: Group related settings
databaseConfig := config.GetStringMap("database.connections.mysql")
redisConfig := config.GetStringMap("redis")

// Good: Use specific getters
debug := config.GetBool("app.debug")
port := config.GetInt("app.port")

// Avoid: Generic getter for typed values
debug := config.Get("app.debug").(bool) // Type assertion required
```

### 3. Environment Detection

```go
// Check environment
if config.IsLocal() {
    // Development-specific code
}

if config.IsProduction() {
    // Production-specific code
}

// Or check specific environment
if config.Env() == "testing" {
    // Testing-specific code
}
```

### 4. Default Values

```go
// Always provide defaults for optional settings
timeout := config.Env("API_TIMEOUT", "30")
maxRetries := config.Env("MAX_RETRIES", "3")
enableCache := config.Env("ENABLE_CACHE", "true")
```

## Security Considerations

### 1. Sensitive Data

Never include sensitive data in version control:

```bash
# .gitignore
.env
.env.local
.env.production
.env.staging
.env.testing

# But keep example files
!.env.example
```

### 2. Production Secrets

Use secure secret management in production:

```env
# Production - use secure secret store
JWT_SECRET=${SECRET_MANAGER_JWT_SECRET}
DB_PASSWORD=${SECRET_MANAGER_DB_PASSWORD}
API_KEY=${SECRET_MANAGER_API_KEY}
```

### 3. Configuration Validation

Validate critical configuration on startup:

```go
func validateConfig() error {
    if config.Env("JWT_SECRET", "") == "" {
        return errors.New("JWT_SECRET is required in production")
    }
    
    if config.IsProduction() && config.GetBool("app.debug") {
        return errors.New("DEBUG should be false in production")
    }
    
    return nil
}
```

## Troubleshooting

### Common Issues

**Configuration Not Loading**
- Check file permissions on `.env` files
- Verify YAML syntax in configuration files
- Ensure environment variables are properly set

**Environment Variables Not Working**
- Check variable names match expected format (`APP_NAME`, not `app_name`)
- Verify `.env` file location (should be in project root)
- Check for syntax errors in `.env` file

**Performance Issues**
- Configuration is loaded once at startup
- Use facade functions for best performance
- Avoid frequent `config.Set()` calls in production

### Debug Configuration

Use the configuration API to debug issues:

```bash
# Check all configuration
curl http://localhost:8888/api/v1/config

# Check specific values
curl http://localhost:8888/api/v1/config/app.debug
curl http://localhost:8888/api/v1/config/database.default
```