package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// AIService provides AI capabilities using Eino framework
type AIService struct {
	chatModel   model.ChatModel
	config      *Config
	tools       map[string]Tool
	agents      map[string]Agent
	chains      map[string]Chain
	mu          sync.RWMutex
	initialized bool
}

// Config holds AI service configuration
type Config struct {
	// Model Configuration
	DefaultModel  string  `json:"default_model" yaml:"default_model"`
	ModelProvider string  `json:"model_provider" yaml:"model_provider"`
	APIKey        string  `json:"api_key" yaml:"api_key"`
	APIBase       string  `json:"api_base" yaml:"api_base"`
	Temperature   float64 `json:"temperature" yaml:"temperature"`
	MaxTokens     int     `json:"max_tokens" yaml:"max_tokens"`

	// Chat Configuration
	SystemPrompt  string `json:"system_prompt" yaml:"system_prompt"`
	MaxHistory    int    `json:"max_history" yaml:"max_history"`
	StreamEnabled bool   `json:"stream_enabled" yaml:"stream_enabled"`

	// Agent Configuration
	AgentTimeout  int `json:"agent_timeout" yaml:"agent_timeout"`
	MaxIterations int `json:"max_iterations" yaml:"max_iterations"`

	// Tool Configuration
	ToolsEnabled bool     `json:"tools_enabled" yaml:"tools_enabled"`
	EnabledTools []string `json:"enabled_tools" yaml:"enabled_tools"`
}

// Tool represents an AI tool that can be called by agents
type Tool interface {
	Name() string
	Description() string
	Execute(ctx context.Context, input map[string]interface{}) (interface{}, error)
	Schema() map[string]interface{}
}

// Agent represents an AI agent that can use tools
type Agent interface {
	Name() string
	Execute(ctx context.Context, input string) (string, error)
	AddTool(tool Tool) error
	RemoveTool(name string) error
	ListTools() []string
}

// Chain represents a sequence of AI operations
type Chain interface {
	Name() string
	Execute(ctx context.Context, input interface{}) (interface{}, error)
	AddStep(step ChainStep) error
	GetSteps() []ChainStep
}

// ChainStep represents a single step in a chain
type ChainStep interface {
	Name() string
	Execute(ctx context.Context, input interface{}) (interface{}, error)
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role      string                 `json:"role"`
	Content   string                 `json:"content"`
	Name      string                 `json:"name,omitempty"`
	ToolCalls []ToolCall             `json:"tool_calls,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// ToolCall represents a tool call in a message
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall represents a function call
type FunctionCall struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// ChatSession represents a chat conversation session
type ChatSession struct {
	ID        string                 `json:"id"`
	Messages  []ChatMessage          `json:"messages"`
	Config    *Config                `json:"config"`
	Context   map[string]interface{} `json:"context"`
	CreatedAt int64                  `json:"created_at"`
	UpdatedAt int64                  `json:"updated_at"`
}

// CompletionRequest represents a completion request
type CompletionRequest struct {
	Messages    []ChatMessage          `json:"messages"`
	Model       string                 `json:"model,omitempty"`
	Temperature *float64               `json:"temperature,omitempty"`
	MaxTokens   *int                   `json:"max_tokens,omitempty"`
	Stream      bool                   `json:"stream,omitempty"`
	Tools       []string               `json:"tools,omitempty"`
	Context     map[string]interface{} `json:"context,omitempty"`
}

// CompletionResponse represents a completion response
type CompletionResponse struct {
	ID       string                 `json:"id"`
	Message  ChatMessage            `json:"message"`
	Usage    Usage                  `json:"usage"`
	Model    string                 `json:"model"`
	Created  int64                  `json:"created"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Usage represents token usage information
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

var (
	instance *AIService
	once     sync.Once
)

// Initialize initializes the global AI service instance
func Initialize(config *Config) error {
	var err error
	once.Do(func() {
		instance = &AIService{
			config: config,
			tools:  make(map[string]Tool),
			agents: make(map[string]Agent),
			chains: make(map[string]Chain),
		}
		err = instance.initialize()
	})
	return err
}

// GetInstance returns the global AI service instance
func GetInstance() *AIService {
	if instance == nil {
		panic("AI service not initialized. Call ai.Initialize() first.")
	}
	return instance
}

// initialize sets up the AI service
func (ai *AIService) initialize() error {
	ai.mu.Lock()
	defer ai.mu.Unlock()

	// TODO: Initialize chat model based on provider
	// This would be implemented based on the specific provider (OpenAI, etc.)

	ai.initialized = true
	return nil
}

// Chat performs a chat completion
func (ai *AIService) Chat(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	ai.mu.RLock()
	defer ai.mu.RUnlock()

	if !ai.initialized {
		return nil, fmt.Errorf("AI service not initialized")
	}

	// Convert messages to Eino format
	messages := make([]*schema.Message, len(req.Messages))
	for i, msg := range req.Messages {
		switch msg.Role {
		case "system":
			messages[i] = schema.SystemMessage(msg.Content)
		case "user":
			messages[i] = schema.UserMessage(msg.Content)
		case "assistant":
			// Convert tool calls if any
			var toolCalls []schema.ToolCall
			for _, tc := range msg.ToolCalls {
				// Convert arguments to JSON string
				argsJSON, _ := json.Marshal(tc.Function.Arguments)
				toolCalls = append(toolCalls, schema.ToolCall{
					ID:   tc.ID,
					Type: tc.Type,
					Function: schema.FunctionCall{
						Name:      tc.Function.Name,
						Arguments: string(argsJSON),
					},
				})
			}
			messages[i] = schema.AssistantMessage(msg.Content, toolCalls)
		default:
			messages[i] = schema.UserMessage(msg.Content)
		}
	}

	// TODO: Use Eino chat model to generate response
	// This would be implemented with actual model integration

	// For now, return a mock response
	response := &CompletionResponse{
		ID: "chatcmpl-" + generateID(),
		Message: ChatMessage{
			Role:    "assistant",
			Content: "This is a mock response. Eino integration in progress.",
		},
		Usage: Usage{
			PromptTokens:     10,
			CompletionTokens: 5,
			TotalTokens:      15,
		},
		Model:   req.Model,
		Created: getCurrentTimestamp(),
	}

	return response, nil
}

// RegisterTool registers a new tool
func (ai *AIService) RegisterTool(tool Tool) error {
	ai.mu.Lock()
	defer ai.mu.Unlock()

	ai.tools[tool.Name()] = tool
	return nil
}

// UnregisterTool removes a tool
func (ai *AIService) UnregisterTool(name string) error {
	ai.mu.Lock()
	defer ai.mu.Unlock()

	delete(ai.tools, name)
	return nil
}

// GetTool retrieves a tool by name
func (ai *AIService) GetTool(name string) (Tool, bool) {
	ai.mu.RLock()
	defer ai.mu.RUnlock()

	tool, exists := ai.tools[name]
	return tool, exists
}

// ListTools returns all registered tools
func (ai *AIService) ListTools() []string {
	ai.mu.RLock()
	defer ai.mu.RUnlock()

	names := make([]string, 0, len(ai.tools))
	for name := range ai.tools {
		names = append(names, name)
	}
	return names
}

// RegisterAgent registers a new agent
func (ai *AIService) RegisterAgent(agent Agent) error {
	ai.mu.Lock()
	defer ai.mu.Unlock()

	ai.agents[agent.Name()] = agent
	return nil
}

// GetAgent retrieves an agent by name
func (ai *AIService) GetAgent(name string) (Agent, bool) {
	ai.mu.RLock()
	defer ai.mu.RUnlock()

	agent, exists := ai.agents[name]
	return agent, exists
}

// ListAgents returns all registered agents
func (ai *AIService) ListAgents() []string {
	ai.mu.RLock()
	defer ai.mu.RUnlock()

	names := make([]string, 0, len(ai.agents))
	for name := range ai.agents {
		names = append(names, name)
	}
	return names
}

// RegisterChain registers a new chain
func (ai *AIService) RegisterChain(chain Chain) error {
	ai.mu.Lock()
	defer ai.mu.Unlock()

	ai.chains[chain.Name()] = chain
	return nil
}

// GetChain retrieves a chain by name
func (ai *AIService) GetChain(name string) (Chain, bool) {
	ai.mu.RLock()
	defer ai.mu.RUnlock()

	chain, exists := ai.chains[name]
	return chain, exists
}

// ListChains returns all registered chains
func (ai *AIService) ListChains() []string {
	ai.mu.RLock()
	defer ai.mu.RUnlock()

	names := make([]string, 0, len(ai.chains))
	for name := range ai.chains {
		names = append(names, name)
	}
	return names
}

// Helper functions
func generateID() string {
	// Generate a unique ID based on timestamp and a simple counter
	return fmt.Sprintf("req_%d", time.Now().UnixNano())
}

func getCurrentTimestamp() int64 {
	return time.Now().Unix()
}

// GetCurrentTimestamp returns the current timestamp (exported for controllers)
func GetCurrentTimestamp() int64 {
	return getCurrentTimestamp()
}
