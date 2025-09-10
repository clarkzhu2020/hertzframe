package main

import (
	"hertzframe/framework/artisan"
	"os"
)

func main() {
	// Create and run the artisan command line tool
	artisan.NewKernel().Handle(os.Args[1:])
}
