package controllers

import (
	"context"
	"hertzframe/framework/controllers"
	"hertzframe/framework/validation"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// UserController handles UserController related requests
type UserController struct {
	controllers.BaseResourceController
}

// Index displays a listing of the resource
func (ctrl *UserController) Index(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Index(ctx, c)
}

// Show displays the specified resource
func (ctrl *UserController) Show(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Show(ctx, c)
}

// Store stores a newly created resource
func (ctrl *UserController) Store(ctx context.Context, c *app.RequestContext) {
	// Create validation request
	var request validation.UserCreateRequest

	// Bind request data
	if err := c.Bind(&request); err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Validate request
	validator := validation.ValidateRequest(c, &request)
	if validator.HasErrors() {
		return // Response already sent by ValidateRequest
	}

	// Process valid data (would normally save to database)
	c.JSON(consts.StatusCreated, utils.H{
		"success": true,
		"message": "User created successfully",
		"data": utils.H{
			"username": request.Username,
			"email":    request.Email,
			"age":      request.Age,
		},
	})
}

// Update updates the specified resource
func (ctrl *UserController) Update(ctx context.Context, c *app.RequestContext) {
	// Get user ID from route parameter
	userID := c.Param("id")

	// Create validation request
	var request validation.UserUpdateRequest

	// Bind request data
	if err := c.Bind(&request); err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Validate request
	validator := validation.ValidateRequest(c, &request)
	if validator.HasErrors() {
		return // Response already sent by ValidateRequest
	}

	// Process valid data (would normally update in database)
	c.JSON(consts.StatusOK, utils.H{
		"success": true,
		"message": "User updated successfully",
		"data": utils.H{
			"id":       userID,
			"username": request.Username,
			"email":    request.Email,
			"age":      request.Age,
		},
	})
}

// Destroy removes the specified resource
func (ctrl *UserController) Destroy(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Destroy(ctx, c)
}
