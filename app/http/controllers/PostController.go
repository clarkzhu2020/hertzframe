package controllers

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// PostController handles PostController related requests
type PostController struct{}

// Index displays a listing of the resource
func (ctrl *PostController) Index(ctx context.Context, c *app.RequestContext) {
	c.JSON(consts.StatusOK, utils.H{
		"message": "PostController index",
	})
}

// Show displays the specified resource
func (ctrl *PostController) Show(ctx context.Context, c *app.RequestContext) {
	id := c.Param("id")
	c.JSON(consts.StatusOK, utils.H{
		"message": "PostController show",
		"id":      id,
	})
}

// Store stores a newly created resource
func (ctrl *PostController) Store(ctx context.Context, c *app.RequestContext) {
	c.JSON(consts.StatusCreated, utils.H{
		"message": "PostController created",
	})
}

// Update updates the specified resource
func (ctrl *PostController) Update(ctx context.Context, c *app.RequestContext) {
	id := c.Param("id")
	c.JSON(consts.StatusOK, utils.H{
		"message": "PostController updated",
		"id":      id,
	})
}

// Destroy removes the specified resource
func (ctrl *PostController) Destroy(ctx context.Context, c *app.RequestContext) {
	id := c.Param("id")
	c.JSON(consts.StatusOK, utils.H{
		"message": "PostController deleted",
		"id":      id,
	})
}
