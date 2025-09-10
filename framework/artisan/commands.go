package artisan

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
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
