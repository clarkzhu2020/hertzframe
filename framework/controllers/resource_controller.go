package controllers

import (
	"context"

	happ "github.com/cloudwego/hertz/pkg/app"
)

// ResourceController defines the interface for resource controllers
type ResourceController interface {
	// Index displays a listing of the resource
	Index(ctx context.Context, c *happ.RequestContext)

	// Show displays the specified resource
	Show(ctx context.Context, c *happ.RequestContext)

	// Store stores a newly created resource
	Store(ctx context.Context, c *happ.RequestContext)

	// Update updates the specified resource
	Update(ctx context.Context, c *happ.RequestContext)

	// Destroy removes the specified resource
	Destroy(ctx context.Context, c *happ.RequestContext)
}

// BaseResourceController provides a base implementation for resource controllers
type BaseResourceController struct {
	Controller
}

// Index displays a listing of the resource
func (rc *BaseResourceController) Index(ctx context.Context, c *happ.RequestContext) {
	rc.Success(ctx, c, "Index method not implemented")
}

// Show displays the specified resource
func (rc *BaseResourceController) Show(ctx context.Context, c *happ.RequestContext) {
	id := rc.Param(c, "id")
	rc.Success(ctx, c, map[string]string{"id": id, "message": "Show method not implemented"})
}

// Store stores a newly created resource
func (rc *BaseResourceController) Store(ctx context.Context, c *happ.RequestContext) {
	rc.Success(ctx, c, "Store method not implemented")
}

// Update updates the specified resource
func (rc *BaseResourceController) Update(ctx context.Context, c *happ.RequestContext) {
	id := rc.Param(c, "id")
	rc.Success(ctx, c, map[string]string{"id": id, "message": "Update method not implemented"})
}

// Destroy removes the specified resource
func (rc *BaseResourceController) Destroy(ctx context.Context, c *happ.RequestContext) {
	id := rc.Param(c, "id")
	rc.Success(ctx, c, map[string]string{"id": id, "message": "Destroy method not implemented"})
}
