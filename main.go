package main

import (
	"hertzframe/bootstrap"
)

func main() {
	// Bootstrap the application
	app := bootstrap.CreateApplication()

	// Start the server
	app.Start()
}
