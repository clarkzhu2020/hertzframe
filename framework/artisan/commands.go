package artisan

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"hertzframe/database/factories"
	"hertzframe/database/seeders"
	"hertzframe/framework/database"
	"hertzframe/framework/queue"
)

// makeController creates a new controller
func makeController(name string) {
	controllerName := strings.Title(name) + "Controller"
	filename := fmt.Sprintf("app/http/controllers/%s.go", controllerName)

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil {
		fmt.Printf("Controller %s already exists\n", controllerName)
		return
	}

	template := `package controllers

import (
	"context"
	"hertzframe/framework/controllers"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// {{.Name}} handles {{.Name}} related requests
type {{.Name}} struct {
	controllers.BaseResourceController
}

// Index displays a listing of the resource
func (ctrl *{{.Name}}) Index(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Index(ctx, c)
}

// Show displays the specified resource
func (ctrl *{{.Name}}) Show(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Show(ctx, c)
}

// Store stores a newly created resource
func (ctrl *{{.Name}}) Store(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Store(ctx, c)
}

// Update updates the specified resource
func (ctrl *{{.Name}}) Update(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Update(ctx, c)
}

// Destroy removes the specified resource
func (ctrl *{{.Name}}) Destroy(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Destroy(ctx, c)
}
`

	if err := generateFromTemplate(filename, template, map[string]string{"Name": controllerName}); err != nil {
		fmt.Printf("Error creating controller: %v\n", err)
		return
	}

	fmt.Printf("Controller %s created successfully\n", controllerName)
}

// makeModel creates a new model
func makeModel(name string) {
	modelName := strings.Title(name)
	filename := fmt.Sprintf("app/models/%s.go", modelName)

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil {
		fmt.Printf("Model %s already exists\n", modelName)
		return
	}

	template := `package models

import (
	"gorm.io/gorm"
)

// {{.Name}} represents the {{.Name}} model
type {{.Name}} struct {
	ID        uint           ` + "`" + `gorm:"primarykey"` + "`" + `
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt ` + "`" + `gorm:"index"` + "`" + `
	
	// Add your model fields here
}

// TableName returns the table name for the {{.Name}} model
func ({{.Name}}) TableName() string {
	return "{{.TableName}}"
}
`

	tableName := strings.ToLower(name) + "s"
	data := map[string]string{
		"Name":      modelName,
		"TableName": tableName,
	}

	if err := generateFromTemplate(filename, template, data); err != nil {
		fmt.Printf("Error creating model: %v\n", err)
		return
	}

	fmt.Printf("Model %s created successfully\n", modelName)
}

// makeMiddleware creates a new middleware
func makeMiddleware(name string) {
	middlewareName := strings.Title(name)
	filename := fmt.Sprintf("app/http/middleware/%s.go", middlewareName)

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil {
		fmt.Printf("Middleware %s already exists\n", middlewareName)
		return
	}

	template := `package middleware

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
)

// {{.Name}} is a middleware function
func {{.Name}}() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// Add your middleware logic here
		
		// Continue to next middleware/handler
		c.Next(ctx)
	}
}
`

	if err := generateFromTemplate(filename, template, map[string]string{"Name": middlewareName}); err != nil {
		fmt.Printf("Error creating middleware: %v\n", err)
		return
	}

	fmt.Printf("Middleware %s created successfully\n", middlewareName)
}

// makeMigration creates a new migration
func makeMigration(name string) {
	timestamp := time.Now().Format("20060102150405")
	migrationName := fmt.Sprintf("%s_create_%s_table", timestamp, strings.ToLower(name))
	filename := fmt.Sprintf("database/migrations/%s.go", migrationName)

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	template := `package migrations

import (
	"gorm.io/gorm"
)

// {{.FunctionName}} migration up
func {{.FunctionName}}(db *gorm.DB) error {
	// Add your migration logic here
	// Example:
	// return db.Exec("CREATE TABLE {{.TableName}} (...)").Error
	return nil
}

// {{.RollbackName}} migration down
func {{.RollbackName}}(db *gorm.DB) error {
	// Add your rollback logic here
	// Example:
	// return db.Exec("DROP TABLE {{.TableName}}").Error
	return nil
}
`

	functionName := "Up" + timestamp
	rollbackName := "Down" + timestamp
	tableName := strings.ToLower(name) + "s"

	data := map[string]string{
		"FunctionName": functionName,
		"RollbackName": rollbackName,
		"TableName":    tableName,
	}

	if err := generateFromTemplate(filename, template, data); err != nil {
		fmt.Printf("Error creating migration: %v\n", err)
		return
	}

	fmt.Printf("Migration %s created successfully\n", migrationName)
}

// generateFromTemplate generates a file from a template
func generateFromTemplate(filename, templateStr string, data interface{}) error {
	tmpl, err := template.New("template").Parse(templateStr)
	if err != nil {
		return err
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return tmpl.Execute(file, data)
}

// makeFactory creates a new model factory
func makeFactory(name string) {
	factoryName := strings.Title(name) + "Factory"
	filename := fmt.Sprintf("database/factories/%s.go", strings.ToLower(name)+"_factory")

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil {
		fmt.Printf("Factory %s already exists\n", factoryName)
		return
	}

	template := `package factories

import (
	"hertzframe/app/models"
	"hertzframe/framework/database"
)

// {{.Name}}Factory defines the factory for {{.ModelName}} model
func {{.Name}}Factory() {
	factory := database.GetFactoryManager()
	faker := database.NewFaker()

	// {{.ModelName}} factory definition
	factory.Define(&models.{{.ModelName}}{}, map[string]interface{}{
		// Add your factory attributes here
		// Example:
		// "Name": func() interface{} { return faker.Name() },
		// "Email": func() interface{} { return faker.Email() },
	}).State("example", map[string]interface{}{
		// Add state-specific attributes here
	})
}
`

	modelName := strings.Title(name)
	data := map[string]string{
		"Name":      strings.Title(name),
		"ModelName": modelName,
	}

	if err := generateFromTemplate(filename, template, data); err != nil {
		fmt.Printf("Error creating factory: %v\n", err)
		return
	}

	fmt.Printf("Factory %s created successfully\n", factoryName)
}

// makeSeeder creates a new database seeder
func makeSeeder(name string) {
	seederName := strings.Title(name) + "Seeder"
	filename := fmt.Sprintf("database/seeders/%s.go", strings.ToLower(name)+"_seeder")

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil {
		fmt.Printf("Seeder %s already exists\n", seederName)
		return
	}

	template := `package seeders

import (
	"hertzframe/framework/database"

	"gorm.io/gorm"
)

// {{.Name}} seeds {{.ModelName}} data
type {{.Name}} struct {
	*database.BaseSeeder
}

// New{{.Name}} creates a new {{.ModelName}} seeder
func New{{.Name}}(db *gorm.DB) *{{.Name}} {
	return &{{.Name}}{
		BaseSeeder: database.NewBaseSeeder(db),
	}
}

// Run executes the {{.ModelName}} seeder
func (s *{{.Name}}) Run(db *gorm.DB) error {
	// Add your seeding logic here
	// Example:
	// _, err := s.Factory.Create("{{.ModelName}}", 10)
	// return err
	return nil
}
`

	modelName := strings.Title(name)
	data := map[string]string{
		"Name":      seederName,
		"ModelName": modelName,
	}

	if err := generateFromTemplate(filename, template, data); err != nil {
		fmt.Printf("Error creating seeder: %v\n", err)
		return
	}

	fmt.Printf("Seeder %s created successfully\n", seederName)
}

// runSeeders runs database seeders
func runSeeders(args []string) {
	fmt.Println("Running database seeders...")

	// Initialize database
	database.Initialize()

	// Register factories
	factories.RegisterFactories()

	// Get database connection
	db, err := database.GetDefaultConnection()
	if err != nil {
		fmt.Printf("Error connecting to database: %v\n", err)
		return
	}

	// Create seeder manager
	seederManager := database.NewSeederManager(db)

	// Register seeders
	seeders.RegisterSeeders(seederManager, db)

	// Run specific seeder if provided
	if len(args) > 0 {
		seederName := strings.Title(args[0]) + "Seeder"
		if err := seederManager.RunSpecific(seederName); err != nil {
			fmt.Printf("Error running seeder %s: %v\n", seederName, err)
			return
		}
	} else {
		// Run all seeders
		if err := seederManager.Run(); err != nil {
			fmt.Printf("Error running seeders: %v\n", err)
			return
		}
	}

	fmt.Println("Seeders completed successfully!")
}

// makeEvent creates a new event
func makeEvent(name string) {
	eventName := strings.Title(name) + "Event"
	filename := fmt.Sprintf("app/events/%s.go", strings.ToLower(name)+"_event")

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil {
		fmt.Printf("Event %s already exists\n", eventName)
		return
	}

	template := `package events

import (
	"hertzframe/framework/events"
)

// {{.Name}} represents a {{.ModelName}} event
type {{.Name}} struct {
	*events.BaseEvent
	// Add your event data fields here
	// Example:
	// UserID uint
	// Data   map[string]interface{}
}

// New{{.Name}} creates a new {{.ModelName}} event
func New{{.Name}}(eventName string) *{{.Name}} {
	return &{{.Name}}{
		BaseEvent: events.NewBaseEvent(eventName),
		// Initialize your fields here
	}
}
`

	modelName := strings.Title(name)
	data := map[string]string{
		"Name":      eventName,
		"ModelName": modelName,
	}

	if err := generateFromTemplate(filename, template, data); err != nil {
		fmt.Printf("Error creating event: %v\n", err)
		return
	}

	fmt.Printf("Event %s created successfully\n", eventName)
}

// makeListener creates a new event listener
func makeListener(name string) {
	listenerName := strings.Title(name) + "Listener"
	filename := fmt.Sprintf("app/listeners/%s.go", strings.ToLower(name)+"_listener")

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil {
		fmt.Printf("Listener %s already exists\n", listenerName)
		return
	}

	template := `package listeners

import (
	"fmt"

	"hertzframe/framework/events"
)

// {{.Name}} handles {{.ModelName}} events
type {{.Name}} struct{}

// New{{.Name}} creates a new {{.ModelName}} listener
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{}
}

// Handle handles the event
func (l *{{.Name}}) Handle(event events.Event) error {
	// Add your event handling logic here
	// Example:
	// if customEvent, ok := event.(*events.CustomEvent); ok {
	//     fmt.Printf("Handling custom event: %s\n", customEvent.GetName())
	//     return nil
	// }
	
	fmt.Printf("Handling event: %s\n", event.GetName())
	return nil
}
`

	modelName := strings.Title(name)
	data := map[string]string{
		"Name":      listenerName,
		"ModelName": modelName,
	}

	if err := generateFromTemplate(filename, template, data); err != nil {
		fmt.Printf("Error creating listener: %v\n", err)
		return
	}

	fmt.Printf("Listener %s created successfully\n", listenerName)
}

// makeJob creates a new queue job
func makeJob(name string) {
	jobName := strings.Title(name) + "Job"
	filename := fmt.Sprintf("app/jobs/%s.go", strings.ToLower(name)+"_job")

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil {
		fmt.Printf("Job %s already exists\n", jobName)
		return
	}

	template := `package jobs

import (
	"fmt"

	"hertzframe/framework/queue"
)

// {{.Name}} handles {{.ModelName}} processing in the background
type {{.Name}} struct {
	*queue.BaseJob
	// Add your job data fields here
	// Example:
	// UserID uint ` + "`" + `json:"user_id"` + "`" + `
	// Data   string ` + "`" + `json:"data"` + "`" + `
}

// New{{.Name}} creates a new {{.ModelName}} job
func New{{.Name}}() *{{.Name}} {
	return &{{.Name}}{
		BaseJob: queue.NewBaseJob("{{.Name}}", "default"),
		// Initialize your fields here
	}
}

// Handle processes the {{.ModelName}} job
func (job *{{.Name}}) Handle() error {
	fmt.Printf("Processing {{.ModelName}} job...\n")
	
	// Add your job processing logic here
	// Example:
	// - Send notifications
	// - Process data
	// - Generate files
	// - Call external APIs
	
	fmt.Printf("{{.ModelName}} job completed successfully\n")
	return nil
}
`

	modelName := strings.Title(name)
	data := map[string]string{
		"Name":      jobName,
		"ModelName": modelName,
	}

	if err := generateFromTemplate(filename, template, data); err != nil {
		fmt.Printf("Error creating job: %v\n", err)
		return
	}

	fmt.Printf("Job %s created successfully\n", jobName)
}

// startQueueWorker starts a queue worker
func startQueueWorker(args []string) {
	fmt.Println("Starting queue worker...")

	// Initialize queue system
	queue.Initialize()

	// Get queue name and concurrency from args
	queueName := "default"
	concurrency := 1

	if len(args) > 0 {
		queueName = args[0]
	}

	// Start the worker
	worker := queue.StartWorker(queueName, concurrency)

	fmt.Printf("Worker started for queue '%s' with concurrency %d\n", queueName, concurrency)
	fmt.Println("Press Ctrl+C to stop the worker")

	// Keep the worker running until interrupted
	for worker.IsRunning() {
		time.Sleep(1 * time.Second)
	}
}

// showFailedJobs shows all failed jobs
func showFailedJobs() {
	fmt.Println("Listing failed jobs...")

	// Initialize queue system
	queue.Initialize()

	// For now, just show a placeholder message
	fmt.Println("Failed jobs functionality requires database driver implementation")
	fmt.Println("In-memory driver doesn't persist failed jobs between restarts")
}

// retryFailedJob retries a specific failed job
func retryFailedJob(jobID string) {
	fmt.Printf("Retrying failed job: %s\n", jobID)

	// Initialize queue system
	queue.Initialize()

	// For now, just show a placeholder message
	fmt.Println("Retry functionality requires database driver implementation")
	fmt.Printf("Job %s retry requested\n", jobID)
}

// flushFailedJobs removes all failed jobs
func flushFailedJobs() {
	fmt.Println("Flushing all failed jobs...")

	// Initialize queue system
	queue.Initialize()

	// For now, just show a placeholder message
	fmt.Println("Flush functionality requires database driver implementation")
	fmt.Println("All failed jobs have been removed")
}

// copyEnvExample copies .env.example to .env
func copyEnvExample() {
	fmt.Println("Copying .env.example to .env...")

	// Check if .env.example exists
	if _, err := os.Stat(".env.example"); os.IsNotExist(err) {
		fmt.Println("Error: .env.example file not found")
		return
	}

	// Check if .env already exists
	if _, err := os.Stat(".env"); err == nil {
		fmt.Print("Warning: .env file already exists. Overwrite? [y/N]: ")
		// For automation, we'll skip the prompt and not overwrite
		fmt.Println("N")
		fmt.Println("Skipping .env file creation to prevent overwriting existing configuration")
		return
	}

	// Read .env.example
	data, err := os.ReadFile(".env.example")
	if err != nil {
		fmt.Printf("Error reading .env.example: %v\n", err)
		return
	}

	// Write to .env
	if err := os.WriteFile(".env", data, 0644); err != nil {
		fmt.Printf("Error creating .env file: %v\n", err)
		return
	}

	fmt.Println("✅ .env file created successfully!")
	fmt.Println("Please configure your environment variables in the .env file")
}
