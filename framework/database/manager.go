package database

import (
	"fmt"
	"log"

	"hertzframe/framework/config"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// ConnectionManager manages database connections
type ConnectionManager struct {
	connections map[string]*gorm.DB
	config      *config.Config
}

// NewConnectionManager creates a new connection manager
func NewConnectionManager(cfg *config.Config) *ConnectionManager {
	return &ConnectionManager{
		connections: make(map[string]*gorm.DB),
		config:      cfg,
	}
}

// Connect establishes a database connection
func (cm *ConnectionManager) Connect(name string) (*gorm.DB, error) {
	// Return existing connection if already established
	if db, exists := cm.connections[name]; exists {
		return db, nil
	}

	// Get connection configuration
	connConfig := cm.config.GetDatabaseConnection(name)
	if connConfig == nil {
		return nil, fmt.Errorf("database connection '%s' not found in configuration", name)
	}

	driver := connConfig["driver"].(string)
	var db *gorm.DB
	var err error

	switch driver {
	case "sqlite":
		db, err = cm.connectSQLite(connConfig)
	case "mysql":
		db, err = cm.connectMySQL(connConfig)
	case "postgres":
		db, err = cm.connectPostgres(connConfig)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database '%s': %v", name, err)
	}

	// Store connection
	cm.connections[name] = db

	// Log successful connection
	log.Printf("Connected to database '%s' using %s driver", name, driver)

	return db, nil
}

// connectSQLite establishes a SQLite connection
func (cm *ConnectionManager) connectSQLite(config map[string]interface{}) (*gorm.DB, error) {
	database := config["database"].(string)
	return gorm.Open(sqlite.Open(database), &gorm.Config{})
}

// connectMySQL establishes a MySQL connection
func (cm *ConnectionManager) connectMySQL(config map[string]interface{}) (*gorm.DB, error) {
	host := config["host"].(string)
	port := config["port"].(string)
	database := config["database"].(string)
	username := config["username"].(string)
	password := config["password"].(string)

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username, password, host, port, database)

	return gorm.Open(mysql.Open(dsn), &gorm.Config{})
}

// connectPostgres establishes a PostgreSQL connection
func (cm *ConnectionManager) connectPostgres(config map[string]interface{}) (*gorm.DB, error) {
	host := config["host"].(string)
	port := config["port"].(string)
	database := config["database"].(string)
	username := config["username"].(string)
	password := config["password"].(string)

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, username, password, database, port)

	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

// GetConnection returns a database connection by name
func (cm *ConnectionManager) GetConnection(name string) *gorm.DB {
	db, _ := cm.Connect(name)
	return db
}

// GetDefaultConnection returns the default database connection
func (cm *ConnectionManager) GetDefaultConnection() *gorm.DB {
	defaultConn := cm.config.GetString("database.default")
	return cm.GetConnection(defaultConn)
}

// Close closes all database connections
func (cm *ConnectionManager) Close() {
	// GORM handles connection pooling automatically
	// We don't need to explicitly close connections
}
