package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	happ "github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// Controller is the base controller struct
type Controller struct {
	// Add common fields that all controllers might need
}

// JSON sends a JSON response
func (c *Controller) JSON(ctx context.Context, rc *happ.RequestContext, statusCode int, data interface{}) {
	rc.JSON(statusCode, data)
}

// Success sends a success JSON response
func (c *Controller) Success(ctx context.Context, rc *happ.RequestContext, data interface{}) {
	response := utils.H{
		"success": true,
		"data":    data,
	}
	c.JSON(ctx, rc, consts.StatusOK, response)
}

// Error sends an error JSON response
func (c *Controller) Error(ctx context.Context, rc *happ.RequestContext, statusCode int, message string) {
	response := utils.H{
		"success": false,
		"message": message,
	}
	c.JSON(ctx, rc, statusCode, response)
}

// NotFound sends a 404 Not Found response
func (c *Controller) NotFound(ctx context.Context, rc *happ.RequestContext, message string) {
	c.Error(ctx, rc, consts.StatusNotFound, message)
}

// ValidationError sends a 422 Unprocessable Entity response for validation errors
func (c *Controller) ValidationError(ctx context.Context, rc *happ.RequestContext, errors interface{}) {
	response := utils.H{
		"success": false,
		"message": "Validation failed",
		"errors":  errors,
	}
	c.JSON(ctx, rc, consts.StatusUnprocessableEntity, response)
}

// Unauthorized sends a 401 Unauthorized response
func (c *Controller) Unauthorized(ctx context.Context, rc *happ.RequestContext, message string) {
	c.Error(ctx, rc, consts.StatusUnauthorized, message)
}

// Forbidden sends a 403 Forbidden response
func (c *Controller) Forbidden(ctx context.Context, rc *happ.RequestContext, message string) {
	c.Error(ctx, rc, consts.StatusForbidden, message)
}

// NoContent sends a 204 No Content response
func (c *Controller) NoContent(ctx context.Context, rc *happ.RequestContext) {
	rc.Status(consts.StatusNoContent)
}

// Redirect sends a redirect response
func (c *Controller) Redirect(ctx context.Context, rc *happ.RequestContext, url string, statusCode int) {
	rc.Redirect(statusCode, []byte(url))
}

// View renders a view template (to be implemented with template engine)
func (c *Controller) View(ctx context.Context, rc *happ.RequestContext, template string, data interface{}) {
	// This would be implemented when we add template engine support
	// For now, we'll just send JSON
	c.JSON(ctx, rc, consts.StatusOK, data)
}

// Request returns the request data
func (c *Controller) Request(rc *happ.RequestContext) *http.Request {
	// This is a simplified implementation
	// In a real implementation, you might want to wrap the request
	return rc.Request
}

// Response returns the response writer
func (c *Controller) Response(rc *happ.RequestContext) http.ResponseWriter {
	// This is a simplified implementation
	// In a real implementation, you might want to wrap the response
	return rc.Response
}

// Bind binds request data to a struct
func (c *Controller) Bind(ctx context.Context, rc *happ.RequestContext, obj interface{}) error {
	// Try to bind JSON data first
	if rc.Request.Header.Get("Content-Type") == "application/json" {
		return json.Unmarshal(rc.Request.Body(), obj)
	}

	// If not JSON, try form data
	// This is a simplified implementation
	return rc.Bind(obj)
}

// Param returns a route parameter
func (c *Controller) Param(rc *happ.RequestContext, key string) string {
	return rc.Param(key)
}

// Query returns a query parameter
func (c *Controller) Query(rc *happ.RequestContext, key string) string {
	return string(rc.Query(key))
}

// PostForm returns a form parameter
func (c *Controller) PostForm(rc *happ.RequestContext, key string) string {
	return string(rc.FormValue(key))
}
