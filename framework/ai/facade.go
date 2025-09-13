package ai

import (
	"context"
	"sync"
)

var (
	globalInstance *AIService
	globalMutex    sync.RWMutex
	isInitialized  bool
)

// Initialize initializes the global AI facade
func InitializeFacade(config *Config) error {
	globalMutex.Lock()
	defer globalMutex.Unlock()

	if isInitialized {
		return nil
	}

	err := Initialize(config)
	if err != nil {
		return err
	}

	globalInstance = GetInstance()
	isInitialized = true
	return nil
}

// Chat performs a chat completion using the global instance
func Chat(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	return getInstance().Chat(ctx, req)
}

// SimpleChat performs a simple chat with just a message
func SimpleChat(ctx context.Context, message string) (string, error) {
	req := &CompletionRequest{
		Messages: []ChatMessage{
			{Role: "user", Content: message},
		},
	}

	resp, err := Chat(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.Message.Content, nil
}

// ChatWithSystem performs a chat with system prompt
func ChatWithSystem(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	req := &CompletionRequest{
		Messages: []ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		},
	}

	resp, err := Chat(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.Message.Content, nil
}

// ChatWithHistory performs a chat with conversation history
func ChatWithHistory(ctx context.Context, messages []ChatMessage) (string, error) {
	req := &CompletionRequest{
		Messages: messages,
	}

	resp, err := Chat(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.Message.Content, nil
}

// RegisterTool registers a tool in the global instance
func RegisterTool(tool Tool) error {
	return getInstance().RegisterTool(tool)
}

// UnregisterTool removes a tool from the global instance
func UnregisterTool(name string) error {
	return getInstance().UnregisterTool(name)
}

// GetTool retrieves a tool from the global instance
func GetTool(name string) (Tool, bool) {
	return getInstance().GetTool(name)
}

// ListTools returns all registered tools
func ListTools() []string {
	return getInstance().ListTools()
}

// RegisterAgent registers an agent in the global instance
func RegisterAgent(agent Agent) error {
	return getInstance().RegisterAgent(agent)
}

// GetAgent retrieves an agent from the global instance
func GetAgent(name string) (Agent, bool) {
	return getInstance().GetAgent(name)
}

// ListAgents returns all registered agents
func ListAgents() []string {
	return getInstance().ListAgents()
}

// ExecuteAgent executes an agent with the given input
func ExecuteAgent(ctx context.Context, agentName, input string) (string, error) {
	agent, exists := GetAgent(agentName)
	if !exists {
		return "", NewAIError(ErrAgentNotFound, "agent not found: "+agentName)
	}

	return agent.Execute(ctx, input)
}

// RegisterChain registers a chain in the global instance
func RegisterChain(chain Chain) error {
	return getInstance().RegisterChain(chain)
}

// GetChain retrieves a chain from the global instance
func GetChain(name string) (Chain, bool) {
	return getInstance().GetChain(name)
}

// ListChains returns all registered chains
func ListChains() []string {
	return getInstance().ListChains()
}

// ExecuteChain executes a chain with the given input
func ExecuteChain(ctx context.Context, chainName string, input interface{}) (interface{}, error) {
	chain, exists := GetChain(chainName)
	if !exists {
		return nil, NewAIError(ErrChainNotFound, "chain not found: "+chainName)
	}

	return chain.Execute(ctx, input)
}

// getInstance returns the global AI service instance
func getInstance() *AIService {
	globalMutex.RLock()
	defer globalMutex.RUnlock()

	if !isInitialized || globalInstance == nil {
		panic("AI facade not initialized. Call ai.InitializeFacade() first.")
	}

	return globalInstance
}

// Utility functions for creating messages
func SystemMessage(content string) ChatMessage {
	return ChatMessage{Role: "system", Content: content}
}

func UserMessage(content string) ChatMessage {
	return ChatMessage{Role: "user", Content: content}
}

func AssistantMessage(content string) ChatMessage {
	return ChatMessage{Role: "assistant", Content: content}
}

// CreateConversation creates a new conversation with messages
func CreateConversation(messages ...ChatMessage) []ChatMessage {
	return messages
}

// AddMessage adds a message to a conversation
func AddMessage(messages []ChatMessage, message ChatMessage) []ChatMessage {
	return append(messages, message)
}

// TrimConversation trims a conversation to the last N messages
func TrimConversation(messages []ChatMessage, maxMessages int) []ChatMessage {
	if len(messages) <= maxMessages {
		return messages
	}
	return messages[len(messages)-maxMessages:]
}
