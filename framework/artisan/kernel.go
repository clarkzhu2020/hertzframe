package artisan

import (
	"fmt"
	"hertzframe/bootstrap"
	"hertzframe/framework/artisan/commands"

	"github.com/spf13/cobra"
)

// Kernel handles Artisan CLI commands
type Kernel struct {
	rootCmd     *cobra.Command
	application *bootstrap.Application
}

// NewKernel creates a new Artisan kernel
func NewKernel() *Kernel {
	return &Kernel{
		rootCmd: &cobra.Command{Use: "artisan"},
	}
}

// NewKernelWithApp creates a new Artisan kernel with application instance
func NewKernelWithApp(app *bootstrap.Application) *Kernel {
	kernel := &Kernel{
		rootCmd:     &cobra.Command{Use: "artisan"},
		application: app,
	}
	kernel.registerCommands()
	return kernel
}

// registerCommands registers all Artisan commands
func (k *Kernel) registerCommands() {
	// Register make commands
	k.rootCmd.AddCommand(MakeControllerCommand())
	k.rootCmd.AddCommand(MakeModelCommand())
	k.rootCmd.AddCommand(MakeMiddlewareCommand())
	k.rootCmd.AddCommand(MakeMigrationCommand())
	k.rootCmd.AddCommand(MakeFactoryCommand())
	k.rootCmd.AddCommand(MakeSeederCommand())
	k.rootCmd.AddCommand(MakeEventCommand())
	k.rootCmd.AddCommand(MakeListenerCommand())
	k.rootCmd.AddCommand(MakeJobCommand())

	// Register database commands
	k.rootCmd.AddCommand(MigrateCommand())
	k.rootCmd.AddCommand(MigrateRollbackCommand())
	k.rootCmd.AddCommand(DbSeedCommand())

	// Register queue commands
	k.rootCmd.AddCommand(QueueWorkCommand())
	k.rootCmd.AddCommand(QueueFailedCommand())
	k.rootCmd.AddCommand(QueueRetryCommand())
	k.rootCmd.AddCommand(QueueFlushCommand())

	// Register server command
	k.rootCmd.AddCommand(ServeCommand())

	// Register env command
	k.rootCmd.AddCommand(EnvExampleCommand())

	// Register the new sql2mod command
	k.rootCmd.AddCommand(commands.Sql2ModCommand())
}

// AddCommand adds a command to the kernel
func (k *Kernel) AddCommand(cmd *cobra.Command) {
	k.rootCmd.AddCommand(cmd)
}

// Handle processes command line arguments
func (k *Kernel) Handle(args []string) {
	k.rootCmd.SetArgs(args)
	if err := k.rootCmd.Execute(); err != nil {
		fmt.Printf("Error executing command: %v\n", err)
	}
}
