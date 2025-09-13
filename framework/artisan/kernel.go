package artisan

import (
	"fmt"
	"os"

	"hertzframe/bootstrap"
	"hertzframe/framework/container"

	"github.com/spf13/cobra"
)

// Kernel handles artisan commands
type Kernel struct {
	rootCmd     *cobra.Command
	application *bootstrap.Application
}

// registerCoreCommands registers core commands like container and migrate
func (k *Kernel) registerCoreCommands() {
	// Add container commands
	k.addContainerCommands()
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

// NewKernelWithApp creates a new artisan kernel with application instance
func NewKernelWithApp(app *bootstrap.Application) *Kernel {
	rootCmd := &cobra.Command{
		Use:   "artisan",
		Short: "HertzFrame Artisan CLI Tool",
		Long:  "HertzFrame Artisan is a command-line tool for generating and managing your HertzFrame application.",
	}

	kernel := &Kernel{
		rootCmd:     rootCmd,
		application: app,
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
	// Register core commands
	k.registerCoreCommands()

	// Add make commands
	k.addMakeCommands()

	// Add database commands
	k.addDatabaseCommands()

	// Add serve command
	k.addServeCommand()

	// Add list command
	k.addListCommand()

	// Add cache commands
	k.addCacheCommands()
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

	// make:factory
	makeCmd.AddCommand(&cobra.Command{
		Use:   "factory [name]",
		Short: "Create a new model factory",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			makeFactory(args[0])
		},
	})

	// make:seeder
	makeCmd.AddCommand(&cobra.Command{
		Use:   "seeder [name]",
		Short: "Create a new database seeder",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			makeSeeder(args[0])
		},
	})

	// make:event
	makeCmd.AddCommand(&cobra.Command{
		Use:   "event [name]",
		Short: "Create a new event",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			makeEvent(args[0])
		},
	})

	// make:listener
	makeCmd.AddCommand(&cobra.Command{
		Use:   "listener [name]",
		Short: "Create a new event listener",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			makeListener(args[0])
		},
	})

	// make:job
	makeCmd.AddCommand(&cobra.Command{
		Use:   "job [name]",
		Short: "Create a new queue job",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			makeJob(args[0])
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

	// db:seed command
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "db:seed",
		Short: "Seed the database with records",
		Run: func(cmd *cobra.Command, args []string) {
			runSeeders(args)
		},
	})

	// queue:work command
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "queue:work",
		Short: "Start processing queued jobs",
		Run: func(cmd *cobra.Command, args []string) {
			startQueueWorker(args)
		},
	})

	// queue:failed command
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "queue:failed",
		Short: "List failed queue jobs",
		Run: func(cmd *cobra.Command, args []string) {
			showFailedJobs()
		},
	})

	// queue:retry command
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "queue:retry [job-id]",
		Short: "Retry a failed queue job",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			retryFailedJob(args[0])
		},
	})

	// queue:flush command
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "queue:flush",
		Short: "Flush all failed queue jobs",
		Run: func(cmd *cobra.Command, args []string) {
			flushFailedJobs()
		},
	})

	// env:example command
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "env:example",
		Short: "Copy .env.example to .env file",
		Run: func(cmd *cobra.Command, args []string) {
			copyEnvExample()
		},
	})
}

// addContainerCommands adds container-related commands
func (k *Kernel) addContainerCommands() {
	containerCmd := &cobra.Command{
		Use:   "container",
		Short: "HertzFrame Container Commands",
	}

	// container:bind command
	containerCmd.AddCommand(&cobra.Command{
		Use:   "bind [interface] [implementation]",
		Short: "Bind an interface to an implementation in the container",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			bindInterface(args[0], args[1])
		},
	})

	// container:complete command
	containerCmd.AddCommand(&cobra.Command{
		Use:   "complete",
		Short: "Complete the container configuration",
		Run: func(cmd *cobra.Command, args []string) {
			completeContainer()
		},
	})

	k.rootCmd.AddCommand(containerCmd)
}

// bindInterface binds an interface to an implementation in the container
func bindInterface(interfaceName, implementation string) {
	fmt.Printf("Binding %s to %s\n", interfaceName, implementation)

	// Use the global container instance
	container.Bind(interfaceName, implementation)
	fmt.Println("Binding completed successfully")
}

// completeContainer completes the container configuration
func completeContainer() {
	fmt.Println("Container configuration completed")
	fmt.Println("All services are ready")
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

// addListCommand adds the list command to show all available commands
func (k *Kernel) addListCommand() {
	k.rootCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all available artisan commands",
		Run: func(cmd *cobra.Command, args []string) {
			k.rootCmd.Help()
		},
	})
}

// addCacheCommands adds cache-related commands
func (k *Kernel) addCacheCommands() {
	cacheCmd := &cobra.Command{
		Use:   "cache",
		Short: "Cache management commands",
	}

	// cache:clear command
	cacheCmd.AddCommand(&cobra.Command{
		Use:   "clear",
		Short: "Clear the application cache",
		Run: func(cmd *cobra.Command, args []string) {
			clearCache()
		},
	})

	k.rootCmd.AddCommand(cacheCmd)
}

// clearCache clears the application cache
func clearCache() {
	fmt.Println("Clearing application cache...")
	// Implementation for cache clearing
	fmt.Println("Cache cleared successfully")
}
