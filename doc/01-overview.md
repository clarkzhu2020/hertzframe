# Overview

## What is HertzFrame?

HertzFrame is a modern, high-performance web application framework for Go that brings Laravel-like ergonomics to the Go ecosystem. Built on top of CloudWeGo's Hertz HTTP framework, it provides developers with familiar patterns and powerful tools for rapid web application development.

## Key Features

### 🚀 **High Performance**
- Built on CloudWeGo Hertz for exceptional performance
- Optimized for high throughput and low latency
- Production-ready with minimal overhead

### 🎯 **Laravel-Inspired Architecture**
- Familiar patterns for developers coming from Laravel/PHP
- Service provider pattern for modular bootstrapping
- Facade pattern for elegant API access
- Artisan-style CLI for rapid development

### 🛠️ **Complete Toolchain**
- **Artisan CLI**: Code generation and project management
- **GORM Integration**: Powerful ORM with multiple database support
- **Migration System**: Database schema versioning
- **Queue System**: Background job processing
- **Event System**: Event-driven architecture
- **Validation**: Request validation with struct-based rules

### 🔧 **Developer Experience**
- **Hot Reload**: Fast development cycle
- **Environment Configuration**: Goravel-compatible .env support
- **Middleware Pipeline**: Flexible request/response processing
- **Dependency Injection**: Clean architecture with container support
- **Logging System**: Multi-channel logging with different outputs

## Core Components

### Framework Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    HertzFrame Application                    │
├─────────────────────────────────────────────────────────────┤
│                       HTTP Layer                            │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   Routing   │  │ Middleware  │  │    Controllers      │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                    Framework Core                           │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   Config    │  │  Container  │  │  Service Providers  │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                    Data Layer                               │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │    GORM     │  │  Database   │  │     Migrations      │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│                Infrastructure Layer                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   Events    │  │    Queue    │  │      Logging        │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### Technology Stack

- **HTTP Framework**: [CloudWeGo Hertz](https://www.cloudwego.io/docs/hertz/) v0.10.2
- **ORM**: [GORM](https://gorm.io/) v1.30.5 
- **CLI**: [Cobra](https://github.com/spf13/cobra) v1.10.1
- **Configuration**: [Viper](https://github.com/spf13/viper) v1.19.0
- **Database Drivers**: SQLite, MySQL, PostgreSQL
- **Go Version**: 1.20+

## Implemented Features

### ✅ **Core Framework**
- [x] Application Bootstrap and Lifecycle
- [x] Service Provider Pattern
- [x] Dependency Injection Container
- [x] Configuration Management with .env Support
- [x] HTTP Kernel and Request Lifecycle

### ✅ **HTTP Layer**
- [x] Route Groups and RESTful Routing
- [x] Middleware Pipeline System
- [x] Controller Base Classes
- [x] Request Validation System
- [x] JSON API Responses

### ✅ **Database Layer**
- [x] GORM Integration
- [x] Database Migration System
- [x] Model Factories and Seeders
- [x] Multiple Database Driver Support

### ✅ **CLI Tools**
- [x] Artisan Command System
- [x] Code Generators (Controllers, Models, Middleware, etc.)
- [x] Database Commands (migrate, seed, rollback)
- [x] Queue Management Commands

### ✅ **Infrastructure**
- [x] Event System with Listeners
- [x] Queue System for Background Jobs
- [x] Multi-Channel Logging System
- [x] Environment-based Configuration

### ✅ **Development Tools**
- [x] Development Server
- [x] Hot Reload Support
- [x] Environment File Management
- [x] Configuration Inspection API

## Performance Characteristics

- **Startup Time**: < 100ms typical application boot
- **Memory Usage**: ~10MB base memory footprint
- **Request Throughput**: Inherits Hertz's high-performance characteristics
- **Concurrent Connections**: Scales with Go's goroutine model

## Use Cases

HertzFrame is ideal for:

- **REST APIs**: JSON APIs with authentication and validation
- **Web Applications**: Full-stack web applications with server-side rendering
- **Microservices**: Lightweight, high-performance microservices
- **Background Processing**: Applications with queue-based job processing
- **Real-time Applications**: Event-driven applications with WebSocket support

## Comparison with Other Frameworks

| Feature | HertzFrame | Gin | Echo | Fiber |
|---------|------------|-----|------|-------|
| Performance | High (Hertz) | High | High | Very High |
| Architecture | Laravel-like | Minimal | Minimal | Express-like |
| CLI Tools | ✅ Artisan | ❌ | ❌ | ❌ |
| ORM Integration | ✅ GORM | Manual | Manual | Manual |
| Service Providers | ✅ | ❌ | ❌ | ❌ |
| Queue System | ✅ | ❌ | ❌ | ❌ |
| Event System | ✅ | ❌ | ❌ | ❌ |

## Getting Started

Ready to start building with HertzFrame? Check out our [Getting Started Guide](./02-getting-started.md) for installation instructions and your first application.

## Next Steps

- [Getting Started](./02-getting-started.md) - Set up your first HertzFrame application
- [Architecture](./03-architecture.md) - Understand the framework's design
- [Configuration](./04-configuration.md) - Learn about environment configuration