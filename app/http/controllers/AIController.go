package controllers

import (
	"context"
	"hertzframe/framework/ai"
	"hertzframe/framework/ai/agents"

	happ "github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

// AIController handles AI-related HTTP requests
type AIController struct{}

// Chat handles chat completion requests
// POST /api/v1/ai/chat
func (aic *AIController) Chat(ctx context.Context, c *happ.RequestContext) {
	var req struct {
		Messages    []ai.ChatMessage       `json:"messages" binding:"required"`
		Model       string                 `json:"model"`
		Temperature *float64               `json:"temperature"`
		MaxTokens   *int                   `json:"max_tokens"`
		Stream      bool                   `json:"stream"`
		Tools       []string               `json:"tools"`
		Context     map[string]interface{} `json:"context"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Create completion request
	completionReq := &ai.CompletionRequest{
		Messages:    req.Messages,
		Model:       req.Model,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      req.Stream,
		Tools:       req.Tools,
		Context:     req.Context,
	}

	// Get response from AI service
	response, err := ai.Chat(ctx, completionReq)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to get AI response",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, response)
}

// SimpleChat handles simple chat requests
// POST /api/v1/ai/simple-chat
func (aic *AIController) SimpleChat(ctx context.Context, c *happ.RequestContext) {
	var req struct {
		Message string `json:"message" binding:"required"`
		Model   string `json:"model"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Get simple chat response
	response, err := ai.SimpleChat(ctx, req.Message)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to get AI response",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message":   req.Message,
		"response":  response,
		"timestamp": ai.GetCurrentTimestamp(),
	})
}

// ExecuteAgent handles agent execution requests
// POST /api/v1/ai/agents/:name/execute
func (aic *AIController) ExecuteAgent(ctx context.Context, c *happ.RequestContext) {
	agentName := string(c.Param("name"))
	if agentName == "" {
		c.JSON(400, utils.H{
			"error": "Agent name is required",
		})
		return
	}

	var req struct {
		Input   string                 `json:"input" binding:"required"`
		Context map[string]interface{} `json:"context"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Execute agent
	response, err := ai.ExecuteAgent(ctx, agentName, req.Input)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to execute agent",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"agent":     agentName,
		"input":     req.Input,
		"output":    response,
		"timestamp": ai.GetCurrentTimestamp(),
	})
}

// ChatWithAgent handles conversational agent requests
// POST /api/v1/ai/agents/:name/chat
func (aic *AIController) ChatWithAgent(ctx context.Context, c *happ.RequestContext) {
	agentName := string(c.Param("name"))
	if agentName == "" {
		c.JSON(400, utils.H{
			"error": "Agent name is required",
		})
		return
	}

	var req struct {
		SessionID string `json:"session_id" binding:"required"`
		Message   string `json:"message" binding:"required"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Get agent
	agent, exists := ai.GetAgent(agentName)
	if !exists {
		c.JSON(404, utils.H{
			"error": "Agent not found",
			"agent": agentName,
		})
		return
	}

	// Check if it's a chat agent
	chatAgent, ok := agent.(*agents.ChatAgent)
	if !ok {
		c.JSON(400, utils.H{
			"error": "Agent does not support chat functionality",
			"agent": agentName,
		})
		return
	}

	// Execute chat
	response, err := chatAgent.Chat(ctx, req.SessionID, req.Message)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to chat with agent",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"agent":      agentName,
		"session_id": req.SessionID,
		"message":    req.Message,
		"response":   response,
		"timestamp":  ai.GetCurrentTimestamp(),
	})
}

// ExecuteChain handles chain execution requests
// POST /api/v1/ai/chains/:name/execute
func (aic *AIController) ExecuteChain(ctx context.Context, c *happ.RequestContext) {
	chainName := string(c.Param("name"))
	if chainName == "" {
		c.JSON(400, utils.H{
			"error": "Chain name is required",
		})
		return
	}

	var req struct {
		Input   interface{}            `json:"input" binding:"required"`
		Context map[string]interface{} `json:"context"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Execute chain
	response, err := ai.ExecuteChain(ctx, chainName, req.Input)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to execute chain",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"chain":     chainName,
		"input":     req.Input,
		"output":    response,
		"timestamp": ai.GetCurrentTimestamp(),
	})
}

// ExecuteTool handles tool execution requests
// POST /api/v1/ai/tools/:name/execute
func (aic *AIController) ExecuteTool(ctx context.Context, c *happ.RequestContext) {
	toolName := string(c.Param("name"))
	if toolName == "" {
		c.JSON(400, utils.H{
			"error": "Tool name is required",
		})
		return
	}

	var req struct {
		Parameters map[string]interface{} `json:"parameters" binding:"required"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Get tool
	tool, exists := ai.GetTool(toolName)
	if !exists {
		c.JSON(404, utils.H{
			"error": "Tool not found",
			"tool":  toolName,
		})
		return
	}

	// Execute tool
	response, err := tool.Execute(ctx, req.Parameters)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to execute tool",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"tool":       toolName,
		"parameters": req.Parameters,
		"result":     response,
		"timestamp":  ai.GetCurrentTimestamp(),
	})
}

// ListTools returns all available tools
// GET /api/v1/ai/tools
func (aic *AIController) ListTools(ctx context.Context, c *happ.RequestContext) {
	tools := ai.ListTools()

	toolsInfo := make([]utils.H, 0, len(tools))
	for _, toolName := range tools {
		if tool, exists := ai.GetTool(toolName); exists {
			toolsInfo = append(toolsInfo, utils.H{
				"name":        tool.Name(),
				"description": tool.Description(),
				"schema":      tool.Schema(),
			})
		}
	}

	c.JSON(200, utils.H{
		"tools": toolsInfo,
		"count": len(toolsInfo),
	})
}

// ListAgents returns all available agents
// GET /api/v1/ai/agents
func (aic *AIController) ListAgents(ctx context.Context, c *happ.RequestContext) {
	agentNames := ai.ListAgents()

	agentsInfo := make([]utils.H, 0, len(agentNames))
	for _, agentName := range agentNames {
		if agent, exists := ai.GetAgent(agentName); exists {
			agentInfo := utils.H{
				"name":  agent.Name(),
				"tools": agent.ListTools(),
			}

			// Add type-specific information
			switch agent.(type) {
			case *agents.ChatAgent:
				agentInfo["type"] = "chat"
				agentInfo["supports_sessions"] = true
			case *agents.ReActAgent:
				agentInfo["type"] = "react"
				agentInfo["supports_reasoning"] = true
			default:
				agentInfo["type"] = "simple"
			}

			agentsInfo = append(agentsInfo, agentInfo)
		}
	}

	c.JSON(200, utils.H{
		"agents": agentsInfo,
		"count":  len(agentsInfo),
	})
}

// ListChains returns all available chains
// GET /api/v1/ai/chains
func (aic *AIController) ListChains(ctx context.Context, c *happ.RequestContext) {
	chainNames := ai.ListChains()

	chainsInfo := make([]utils.H, 0, len(chainNames))
	for _, chainName := range chainNames {
		if chain, exists := ai.GetChain(chainName); exists {
			steps := chain.GetSteps()
			stepNames := make([]string, len(steps))
			for i, step := range steps {
				stepNames[i] = step.Name()
			}

			chainsInfo = append(chainsInfo, utils.H{
				"name":       chain.Name(),
				"steps":      stepNames,
				"step_count": len(steps),
			})
		}
	}

	c.JSON(200, utils.H{
		"chains": chainsInfo,
		"count":  len(chainsInfo),
	})
}

// GetSystemInfo returns AI system information
// GET /api/v1/ai/info
func (aic *AIController) GetSystemInfo(ctx context.Context, c *happ.RequestContext) {
	c.JSON(200, utils.H{
		"system":    "HertzFrame AI System",
		"framework": "Eino by CloudWeGo",
		"version":   "1.0.0",
		"features": []string{
			"Chat Completions",
			"AI Agents",
			"Tool Execution",
			"Chain Processing",
			"Conversation Memory",
			"Streaming Support",
		},
		"stats": utils.H{
			"tools":  len(ai.ListTools()),
			"agents": len(ai.ListAgents()),
			"chains": len(ai.ListChains()),
		},
		"timestamp": ai.GetCurrentTimestamp(),
	})
}

// ClearAgentSession clears a chat agent's conversation history
// DELETE /api/v1/ai/agents/:name/sessions/:sessionId
func (aic *AIController) ClearAgentSession(ctx context.Context, c *happ.RequestContext) {
	agentName := string(c.Param("name"))
	sessionID := string(c.Param("sessionId"))

	if agentName == "" || sessionID == "" {
		c.JSON(400, utils.H{
			"error": "Agent name and session ID are required",
		})
		return
	}

	// Get agent
	agent, exists := ai.GetAgent(agentName)
	if !exists {
		c.JSON(404, utils.H{
			"error": "Agent not found",
			"agent": agentName,
		})
		return
	}

	// Check if it's a chat agent
	chatAgent, ok := agent.(*agents.ChatAgent)
	if !ok {
		c.JSON(400, utils.H{
			"error": "Agent does not support session management",
			"agent": agentName,
		})
		return
	}

	// Clear session
	chatAgent.ClearConversation(sessionID)

	c.JSON(200, utils.H{
		"message":    "Session cleared successfully",
		"agent":      agentName,
		"session_id": sessionID,
		"timestamp":  ai.GetCurrentTimestamp(),
	})
}
