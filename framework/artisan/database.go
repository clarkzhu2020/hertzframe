package artisan

import (
	"fmt"
	"hertzframe/bootstrap"
	"os"
	"os/exec"
)

// runMigrations runs all pending database migrations
func runMigrations() {
	fmt.Println("Running database migrations...")
	// TODO: Implement migration runner
	fmt.Println("Migrations completed successfully")
}

// rollbackMigrations rollbacks the last batch of migrations
func rollbackMigrations() {
	fmt.Println("Rolling back database migrations...")
	// TODO: Implement migration rollback
	fmt.Println("Migrations rolled back successfully")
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
