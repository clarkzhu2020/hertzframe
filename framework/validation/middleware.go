package validation

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// ValidationMiddleware creates a middleware for automatic validation
func ValidationMiddleware() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// Add validator to context for use in controllers
		validator := NewValidator()
		c.Set("validator", validator)
		c.Next(ctx)
	}
}

// ValidateRequest validates request data and returns errors if any
func ValidateRequest(c *app.RequestContext, data interface{}) *Validator {
	validator := NewValidator()

	if !validator.Validate(data) {
		// Return validation errors as JSON
		c.JSON(consts.StatusUnprocessableEntity, utils.H{
			"success": false,
			"message": "Validation failed",
			"errors":  validator.GetErrors(),
		})
		c.Abort()
		return validator
	}

	return validator
}

// GetValidator gets the validator from context
func GetValidator(c *app.RequestContext) *Validator {
	if v, exists := c.Get("validator"); exists {
		if validator, ok := v.(*Validator); ok {
			return validator
		}
	}
	return NewValidator()
}
