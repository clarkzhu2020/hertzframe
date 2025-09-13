package main

import (
	"os"

	"hertzframe/bootstrap"
	"hertzframe/framework/artisan"
)

func main() {
	// Create application instance for artisan commands
	app := bootstrap.CreateApplication()

	// Create artisan kernel with application instance
	kernel := artisan.NewKernelWithApp(app)

	// Handle command line arguments
	kernel.Handle(os.Args[1:])
}
