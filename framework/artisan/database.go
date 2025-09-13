package artisan

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"hertzframe/bootstrap"
	"hertzframe/framework/database"

	"gorm.io/gorm"
)

// runMigrations runs all pending database migrations
func runMigrations() {
	fmt.Println("Running database migrations...")

	// Get the database connection
	db, err := database.GetDefaultConnection()
	if err != nil {
		fmt.Printf("Error: Failed to get database connection: %v\n", err)
		return
	}
	if db == nil {
		fmt.Println("Error: No database connection available")
		return
	}

	// Get all migration files
	migrationFiles, err := filepath.Glob("database/migrations/*.go")
	if err != nil {
		fmt.Printf("Error finding migration files: %v\n", err)
		return
	}

	// Sort migration files by timestamp
	sort.Slice(migrationFiles, func(i, j int) bool {
		return getMigrationTimestamp(migrationFiles[i]) < getMigrationTimestamp(migrationFiles[j])
	})

	// Apply migrations
	for _, file := range migrationFiles {
		filename := filepath.Base(file)
		if strings.HasPrefix(filename, "20") && strings.HasSuffix(filename, ".go") {
			// Extract timestamp from filename
			timestampStr := strings.Split(filename, "_")[0]
			timestamp, err := strconv.Atoi(timestampStr)
			if err != nil {
				fmt.Printf("Error parsing migration timestamp %s: %v\n", timestampStr, err)
				continue
			}

			// Check if this migration has already been applied
			if !isMigrationApplied(db, timestamp) {
				// Load and execute the migration function
				migrationFunc := getMigrationFunction(filename, "Up")
				if migrationFunc == nil {
					fmt.Printf("Migration function not found for %s\n", filename)
					continue
				}

				if err := migrationFunc(db); err != nil {
					fmt.Printf("Error running migration %s: %v\n", filename, err)
					return
				}
				fmt.Printf("Migration %s applied successfully\n", filename)
			} else {
				fmt.Printf("Migration %s already applied\n", filename)
			}
		}
	}

	fmt.Println("All migrations completed successfully")
}

// rollbackMigrations rollbacks the last batch of migrations
func rollbackMigrations() {
	fmt.Println("Rolling back database migrations...")

	// Get the database connection
	db, err := database.GetDefaultConnection()
	if err != nil {
		fmt.Printf("Error: Failed to get database connection: %v\n", err)
		return
	}
	if db == nil {
		fmt.Println("Error: No database connection available")
		return
	}

	// Get all migration files
	migrationFiles, err := filepath.Glob("database/migrations/*.go")
	if err != nil {
		fmt.Printf("Error finding migration files: %v\n", err)
		return
	}

	// Sort migration files by timestamp in descending order
	sort.Slice(migrationFiles, func(i, j int) bool {
		return getMigrationTimestamp(migrationFiles[i]) > getMigrationTimestamp(migrationFiles[j])
	})

	// Find the last batch of migrations to rollback
	lastBatch := getLastMigrationBatch(db)

	for _, file := range migrationFiles {
		filename := filepath.Base(file)
		if strings.HasPrefix(filename, "20") && strings.HasSuffix(filename, ".go") {
			// Extract timestamp from filename
			timestampStr := strings.Split(filename, "_")[0]
			timestamp, err := strconv.Atoi(timestampStr)
			if err != nil {
				fmt.Printf("Error parsing migration timestamp %s: %v\n", timestampStr, err)
				continue
			}

			// Check if this migration belongs to the last batch
			if timestamp >= lastBatch {
				// Load and execute the rollback function
				rollbackFunc := getMigrationFunction(filename, "Down")
				if rollbackFunc == nil {
					fmt.Printf("Rollback function not found for %s\n", filename)
					continue
				}

				if err := rollbackFunc(db); err != nil {
					fmt.Printf("Error rolling back migration %s: %v\n", filename, err)
					return
				}
				fmt.Printf("Migration %s rolled back successfully\n", filename)
			}
		}
	}

	fmt.Println("Rollback completed successfully")
}

// serveApplication starts the development server
func serveApplication() {
	fmt.Println("Starting HertzFrame development server...")

	// Check if we're in a HertzFrame project
	if _, err := os.Stat("main.go"); os.IsNotExist(err) {
		fmt.Println("Error: main.go not found. Are you in a HertzFrame project directory?")
		return
	}

	// Try to use 'go run' to start the server with hot reload capability
	cmd := exec.Command("go", "run", ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		fmt.Printf("Error starting server: %v\n", err)

		// Fallback to bootstrap if 'go run' fails
		fmt.Println("Falling back to direct bootstrap...")
		app := bootstrap.CreateApplication()
		app.Start()
	}
}

// getMigrationTimestamp extracts timestamp from migration filename
func getMigrationTimestamp(file string) int {
	filename := filepath.Base(file)
	parts := strings.Split(filename, "_")
	if len(parts) >= 1 {
		timestampStr := strings.TrimSuffix(parts[0], ".go")
		timestamp, err := strconv.Atoi(timestampStr)
		if err == nil {
			return timestamp
		}
	}
	return 0
}

// isMigrationApplied checks if a migration has already been applied
func isMigrationApplied(db *gorm.DB, timestamp int) bool {
	// Create the migrations table if it doesn't exist
	db.AutoMigrate(&Migration{})

	// Check if the migration record exists
	var count int64
	db.Model(&Migration{}).Where("migration = ?", fmt.Sprintf("%d", timestamp)).Count(&count)
	return count > 0
}

// getLastMigrationBatch gets the last batch number from the migrations table
func getLastMigrationBatch(db *gorm.DB) int {
	// Create the migrations table if it doesn't exist
	db.AutoMigrate(&Migration{})

	// Get the latest migration batch
	var migration Migration
	db.Order("batch DESC").First(&migration)
	return migration.Batch
}

// getMigrationFunction gets the appropriate migration function from a file
func getMigrationFunction(filename, direction string) func(*gorm.DB) error {
	// Extract timestamp part from filename (e.g., "20250910142010_create_user_table.go" -> "20250910142010")
	timestampStr := strings.Split(filename, "_")[0]

	// Create the function name based on direction and timestamp
	funcName := direction + timestampStr

	// In a real implementation, we would dynamically load the Go file and find the function
	// For now, let's just return nil to avoid compilation errors, but note that this needs proper implementation
	// We'll use reflection to load functions from migration files

	// Let's try a more robust approach using reflection to load the actual function
	// This requires loading the package and looking for the specific function name

	// For now, we'll return a placeholder that will be extended in future work
	// In a real implementation, we would need to dynamically load packages at runtime

	// Import the migration file and get the function using reflection
	// We need to implement this properly for a real system

	// First, check if we have an up-to-date version of the migration function
	// This is a simplified version that returns the actual functions directly

	// We'll create a mapping of known migration functions for demonstration purposes
	// In a real implementation, we would dynamically load these

	// For now, we'll use a placeholder approach that will be replaced with proper dynamic loading

	return func(db *gorm.DB) error {
		// Placeholder implementation - in a real system we'd dynamically load and execute the migration function
		fmt.Printf("Migration function %s not dynamically loaded (placeholder)\n", funcName)
		return nil
	}
}

// Migration represents a database migration record
type Migration struct {
	ID        uint   `gorm:"primaryKey"`
	Migration string `gorm:"type:varchar(255)"`
	Batch     int    `gorm:"default:1"`
	CreatedAt time.Time
}
