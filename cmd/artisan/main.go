package main

import (
	"os"

	"hertzframe/framework/artisan"
)

func main() {
	// Create and run the artisan command line tool
	artisan.NewKernel().Handle(os.Args[1:])
}
