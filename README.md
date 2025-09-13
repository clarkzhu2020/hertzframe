# HertzFrame

A modern, high-performance web application framework for Go, built on top of CloudWeGo's Hertz HTTP framework. Inspired by Laravel and Goravel, HertzFrame provides a structured, expressive, and developer-friendly environment for Go-based web development.

## ✨ Features

- **🚀 High Performance** - Built on CloudWeGo Hertz for exceptional performance
- **🎯 Laravel-Inspired** - Familiar patterns for rapid development
- **🛠️ Complete Toolchain** - Artisan CLI, ORM, migrations, queues, events
- **🔧 Developer Experience** - Hot reload, code generation, rich debugging tools
- **📦 Modular Architecture** - Service providers, dependency injection, clean separation
- **🗃️ Database Integration** - GORM ORM with multiple database support
- **⚡ Background Processing** - Queue system for background jobs
- **📊 Logging & Monitoring** - Multi-channel logging system
- **🌍 Environment Management** - Goravel-compatible .env configuration

## 📚 Documentation

Comprehensive documentation is available in the [`doc/`](./doc/) directory:

### Getting Started
- [📖 Overview](./doc/01-overview.md) - Framework introduction and key features  
- [🚀 Getting Started](./doc/02-getting-started.md) - Installation and quick setup
- [🏗️ Architecture](./doc/03-architecture.md) - System architecture and design patterns
- [⚙️ Configuration](./doc/04-configuration.md) - Environment variables and configuration

### Core Features
- [🛤️ Routing](./doc/05-routing.md) - HTTP routing and route groups
- [🎮 Controllers](./doc/06-controllers.md) - Request handling and controller structure
- [🔀 Middleware](./doc/07-middleware.md) - Request/response middleware system
- [🗃️ Database](./doc/08-database.md) - ORM, migrations, and database operations
- [📋 Models & Factories](./doc/09-models-factories.md) - Data models and factories
- [📡 Events & Listeners](./doc/10-events-listeners.md) - Event-driven architecture
- [📦 Queue System](./doc/11-queue-system.md) - Background job processing
- [✅ Validation](./doc/12-validation.md) - Request validation system
- [📝 Logging](./doc/13-logging.md) - Application logging and monitoring

### Development Tools
- [⚒️ Artisan CLI](./doc/14-artisan-cli.md) - Command-line tools and code generation
- [🔧 Service Providers](./doc/15-service-providers.md) - Dependency injection and services
- [🧪 Testing](./doc/16-testing.md) - Testing strategies and best practices
- [🚀 Deployment](./doc/17-deployment.md) - Production deployment guide

### Reference
- [📋 Features Overview](./doc/features-overview.md) - Complete feature list and status
- [📖 API Reference](./doc/18-api-reference.md) - Complete API documentation

## 🚀 Quick Start

### Prerequisites
- Go 1.20+
- Git

### Installation

```bash
# Clone the repository
git clone https://github.com/your-org/hertzframe.git
cd hertzframe

# Initialize Go modules
go mod init hertzframe
go mod tidy

# Set up environment
go run . env:example

# Start development server
go run . serve
```

Visit `http://localhost:8888` - your HertzFrame application is running!

### Your First API

```bash
# Generate a controller
go run . make controller UserController

# Generate a model
go run . make model User

# Create and run migration
go run . make migration CreateUsersTable
go run . migrate
```

## 🏗️ Architecture

HertzFrame follows a layered, modular architecture:

```
┌─────────────────────────────────────────┐
│              HTTP Layer                 │
│    Routing │ Middleware │ Controllers   │
├─────────────────────────────────────────┤
│           Application Layer             │
│    Models │ Events │ Jobs │ Factories   │
├─────────────────────────────────────────┤
│            Framework Core               │
│   Config │ Container │ Service Providers│
├─────────────────────────────────────────┤
│             Data Layer                  │
│      GORM │ Database │ Migrations       │
├─────────────────────────────────────────┤
│          Infrastructure                 │
│    Events │ Queue │ Logging │ CLI       │
└─────────────────────────────────────────┘
```

## 🛠️ Available Commands

### Code Generation
```bash
go run . make controller UserController
go run . make model User  
go run . make middleware Auth
go run . make migration CreateUsersTable
go run . make factory UserFactory
go run . make seeder UserSeeder
go run . make event UserRegistered
go run . make listener SendWelcomeEmail
go run . make job ProcessOrder
```

### Database Management
```bash
go run . migrate              # Run migrations
go run . migrate:rollback     # Rollback migrations
go run . db:seed             # Run seeders
```

### Queue Management
```bash
go run . queue:work          # Start queue worker
go run . queue:failed        # List failed jobs
go run . queue:retry [id]    # Retry failed job
```

### Development
```bash
go run . serve               # Start development server
go run . env:example         # Copy .env.example to .env
```

## 📊 Feature Status

| Component | Status | Features |
|-----------|--------|---------|
| 🚀 Core Framework | ✅ 100% | Bootstrap, Service Providers, DI Container |
| 🌐 HTTP Layer | ✅ 100% | Routing, Middleware, Controllers, Validation |
| 🗃️ Database | ✅ 100% | GORM, Migrations, Factories, Seeders |
| 📡 Events | ✅ 100% | Event Dispatcher, Listeners, System Events |
| 📦 Queue System | ✅ 100% | Job Processing, Workers, Failed Job Handling |
| 📝 Logging | ✅ 100% | Multi-channel, Structured Logging |
| ⚒️ CLI Tools | ✅ 100% | Code Generation, Database Commands |
| ⚙️ Configuration | ✅ 100% | .env Support, Environment-specific Config |

**Overall: 78/78 Features Complete (100%)**

## 🎯 What You Can Build

### ✅ REST APIs
- CRUD operations with validation
- Authentication & authorization
- JSON request/response handling
- API versioning

### ✅ Web Applications
- Server-side rendered apps
- Session management
- Static file serving
- Cookie handling

### ✅ Background Processing
- Queue-based job processing
- Event-driven architecture
- Email notifications
- Data processing pipelines

### ✅ Command-Line Tools
- Custom CLI commands
- Database management
- Data import/export
- Maintenance tasks

## 🏢 Technology Stack

- **HTTP Framework**: [CloudWeGo Hertz](https://www.cloudwego.io/docs/hertz/) v0.10.2
- **ORM**: [GORM](https://gorm.io/) v1.30.5
- **CLI**: [Cobra](https://github.com/spf13/cobra) v1.10.1  
- **Configuration**: [Viper](https://github.com/spf13/viper) v1.19.0
- **Environment**: [godotenv](https://github.com/joho/godotenv) v1.5.1
- **Databases**: SQLite, MySQL, PostgreSQL
- **Go Version**: 1.20+

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

### Development Setup

```bash
# Clone and setup
git clone https://github.com/your-org/hertzframe.git
cd hertzframe
go mod tidy

# Run tests
go test ./...

# Start development server
go run . serve
```

## 📄 License

HertzFrame is open-source software licensed under the [MIT License](LICENSE).

## 🙏 Acknowledgments

- [CloudWeGo Hertz](https://www.cloudwego.io/docs/hertz/) - High-performance HTTP framework
- [Laravel](https://laravel.com/) - Inspiration for architecture and patterns
- [Goravel](https://www.goravel.dev/) - Go framework patterns and conventions
- [GORM](https://gorm.io/) - Fantastic ORM for Go

## 📞 Support

- **Documentation**: [./doc/README.md](./doc/README.md)
- **Issues**: [GitHub Issues](https://github.com/your-org/hertzframe/issues)
- **Discussions**: [GitHub Discussions](https://github.com/your-org/hertzframe/discussions)

---

**Built with ❤️ by the HertzFrame Team**