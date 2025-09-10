package artisan

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Kernel handles artisan commands
type Kernel struct {
	rootCmd *cobra.Command
}

// NewKernel creates a new artisan kernel
func NewKernel() *Kernel {
	rootCmd := &cobra.Command{
		Use:   "artisan",
		Short: "HertzFrame Artisan CLI Tool",
		Long:  "HertzFrame Artisan is a command-line tool for generating and managing your HertzFrame application.",
	}

	kernel := &Kernel{
		rootCmd: rootCmd,
	}

	// Register default commands
	kernel.registerCommands()

	return kernel
}

// Handle processes command line arguments
func (k *Kernel) Handle(args []string) {
	k.rootCmd.SetArgs(args)
	if err := k.rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// registerCommands registers all available artisan commands
func (k *Kernel) registerCommands() {
	// Add make commands
	k.addMakeCommands()

	// Add database commands
	k.addDatabaseCommands()

	// Add serve command
	k.addServeCommand()
}

// addMakeCommands adds all make commands
func (k *Kernel) addMakeCommands() {
	makeCmd := &cobra.Command{
		Use:   "make",
		Short: "Create various application components",
	}

	// make:controller
	makeCmd.AddCommand(&cobra.Command{
		Use:   "controller [name]",
		Short: "Create a new controller",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			makeController(args[0])
		},
	})

	// make:model
	makeCmd.AddCommand(&cobra.Command{
		Use:   "model [name]",
		Short: "Create a new model",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			makeModel(args[0])
		},
	})

	// make:middleware
	makeCmd.AddCommand(&cobra.Command{
		Use:   "middleware [name]",
		Short: "Create a new middleware",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			makeMiddleware(args[0])
		},
	})

	// make:migration
	makeCmd.AddCommand(&cobra.Command{
		Use:   "migration [name]",
		Short: "Create a new migration",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			makeMigration(args[0])
		},
	})

	k.rootCmd.AddCommand(makeCmd)
}

// addDatabaseCommands adds database-related commands
func (k *Kernel) addDatabaseCommands() {
	// migrate command
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations",
		Run: func(cmd *cobra.Command, args []string) {
			runMigrations()
		},
	})

	// migrate:rollback command
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "migrate:rollback",
		Short: "Rollback database migrations",
		Run: func(cmd *cobra.Command, args []string) {
			rollbackMigrations()
		},
	})
}

// addServeCommand adds the serve command to start the development server
func (k *Kernel) addServeCommand() {
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "serve",
		Short: "Start the HertzFrame development server",
		Run: func(cmd *cobra.Command, args []string) {
			serveApplication()
		},
	})
}
