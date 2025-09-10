package controllers

import (
	"context"
	"hertzframe/framework/controllers"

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
	ctrl.BaseResourceController.Store(ctx, c)
}

// Update updates the specified resource
func (ctrl *UserController) Update(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Update(ctx, c)
}

// Destroy removes the specified resource
func (ctrl *UserController) Destroy(ctx context.Context, c *app.RequestContext) {
	ctrl.BaseResourceController.Destroy(ctx, c)
}
