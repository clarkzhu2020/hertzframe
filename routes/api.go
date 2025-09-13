package routes

import (
	"context"
	"hertzframe/app/http/controllers"
	"hertzframe/framework/routing"

	happ "github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

// RegisterAPIRoutes registers all API routes
func RegisterAPIRoutes(router *routing.Router) {
	// API version 1 group
	v1 := router.Group("/api/v1")
	{
		// Users API
		users := v1.Group("/users")
		{
			userController := &controllers.UserController{}
			users.GET("/", userController.Index)
			users.GET("/:id", userController.Show)
			users.POST("/", userController.Store)
			users.PUT("/:id", userController.Update)
			users.DELETE("/:id", userController.Destroy)
		}

		// Posts API
		posts := v1.Group("/posts")
		{
			postController := &controllers.PostController{}
			posts.GET("/", postController.Index)
			posts.GET("/:id", postController.Show)
			posts.POST("/", postController.Store)
			posts.PUT("/:id", postController.Update)
			posts.DELETE("/:id", postController.Destroy)
		}

		// Health check endpoint
		v1.GET("/health", func(ctx context.Context, c *happ.RequestContext) {
			c.JSON(200, utils.H{
				"status":    "ok",
				"timestamp": utils.H{},
				"version":   "1.0.0",
				"framework": "HertzFrame",
			})
		})

		// Configuration endpoints
		config := v1.Group("/config")
		{
			configController := &controllers.ConfigController{}
			config.GET("/", configController.Index)
			config.GET("/:key", configController.Show)
		}

		// Mail endpoints
		mail := v1.Group("/mail")
		{
			mailController := &controllers.MailController{}
			mail.POST("/send", mailController.SendBasicEmail)
			mail.POST("/send-html", mailController.SendHTMLEmail)
			mail.POST("/send-attachment", mailController.SendEmailWithAttachment)
			mail.POST("/send-bulk", mailController.SendBulkEmail)
			mail.POST("/welcome", mailController.SendWelcomeEmail)
			mail.POST("/password-reset", mailController.SendPasswordResetEmail)
			mail.POST("/queue", mailController.QueueEmail)
			mail.POST("/test", mailController.TestConnection)
			mail.GET("/config", mailController.GetMailConfig)
		}

		// AI endpoints (Eino Integration)
		ai := v1.Group("/ai")
		{
			aiController := &controllers.AIController{}

			// Chat endpoints
			ai.POST("/chat", aiController.Chat)
			ai.POST("/simple-chat", aiController.SimpleChat)

			// Agent endpoints
			ai.GET("/agents", aiController.ListAgents)
			ai.POST("/agents/:name/execute", aiController.ExecuteAgent)
			ai.POST("/agents/:name/chat", aiController.ChatWithAgent)
			ai.DELETE("/agents/:name/sessions/:sessionId", aiController.ClearAgentSession)

			// Tool endpoints
			ai.GET("/tools", aiController.ListTools)
			ai.POST("/tools/:name/execute", aiController.ExecuteTool)

			// Chain endpoints
			ai.GET("/chains", aiController.ListChains)
			ai.POST("/chains/:name/execute", aiController.ExecuteChain)

			// System info
			ai.GET("/info", aiController.GetSystemInfo)
		}

		// Redis management endpoints
		redis := v1.Group("/redis")
		{
			redisController := &controllers.RedisController{}

			// Redis info and status
			redis.GET("/info", redisController.Info)
			redis.GET("/keys", redisController.GetKeys)
			redis.POST("/command", redisController.ExecuteCommand)
			redis.POST("/incr", redisController.Increment)

			// Cache management
			cache := redis.Group("/cache")
			{
				cache.GET("/:key", redisController.GetCacheKey)
				cache.POST("/", redisController.SetCacheKey)
				cache.DELETE("/:key", redisController.DeleteCacheKey)
				cache.DELETE("/flush", redisController.FlushCache)
			}

			// Queue management
			queue := redis.Group("/queue")
			{
				queue.GET("/stats", redisController.GetQueueStats)
				queue.DELETE("/:name/purge", redisController.PurgeQueue)
			}

			// Session management
			session := redis.Group("/session")
			{
				session.GET("/:id", redisController.GetSession)
				session.DELETE("/:id", redisController.DeleteSession)
			}
		}
	}
}
