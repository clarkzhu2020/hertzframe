package agents

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"hertzframe/framework/ai"
)

// SimpleAgent is a basic implementation of an AI agent
type SimpleAgent struct {
	name          string
	systemPrompt  string
	tools         map[string]ai.Tool
	maxIterations int
	mu            sync.RWMutex
}

// NewSimpleAgent creates a new simple agent
func NewSimpleAgent(name, systemPrompt string) *SimpleAgent {
	return &SimpleAgent{
		name:          name,
		systemPrompt:  systemPrompt,
		tools:         make(map[string]ai.Tool),
		maxIterations: 10,
	}
}

// Name returns the agent name
func (a *SimpleAgent) Name() string {
	return a.name
}

// Execute runs the agent with the given input
func (a *SimpleAgent) Execute(ctx context.Context, input string) (string, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	// Prepare the conversation
	messages := []ai.ChatMessage{
		{Role: "system", Content: a.systemPrompt},
		{Role: "user", Content: input},
	}

	// If tools are available, add tool instructions
	if len(a.tools) > 0 {
		toolsDescription := a.generateToolsDescription()
		systemMsg := a.systemPrompt + "\n\nAvailable tools:\n" + toolsDescription
		messages[0].Content = systemMsg
	}

	// Execute the conversation
	req := &ai.CompletionRequest{
		Messages: messages,
		Tools:    a.ListTools(),
	}

	response, err := ai.Chat(ctx, req)
	if err != nil {
		return "", ai.WrapError(ai.ErrAgentExecutionFailed, "failed to execute agent", err)
	}

	return response.Message.Content, nil
}

// AddTool adds a tool to the agent
func (a *SimpleAgent) AddTool(tool ai.Tool) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.tools[tool.Name()] = tool
	return nil
}

// RemoveTool removes a tool from the agent
func (a *SimpleAgent) RemoveTool(name string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	delete(a.tools, name)
	return nil
}

// ListTools returns all tool names
func (a *SimpleAgent) ListTools() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()

	names := make([]string, 0, len(a.tools))
	for name := range a.tools {
		names = append(names, name)
	}
	return names
}

// SetMaxIterations sets the maximum number of iterations
func (a *SimpleAgent) SetMaxIterations(max int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.maxIterations = max
}

// generateToolsDescription creates a description of available tools
func (a *SimpleAgent) generateToolsDescription() string {
	var descriptions []string

	for _, tool := range a.tools {
		desc := fmt.Sprintf("- %s: %s", tool.Name(), tool.Description())
		descriptions = append(descriptions, desc)
	}

	return strings.Join(descriptions, "\n")
}

// ReActAgent implements a ReAct (Reasoning + Acting) agent pattern
type ReActAgent struct {
	*SimpleAgent
	maxThoughts int
}

// NewReActAgent creates a new ReAct agent
func NewReActAgent(name string) *ReActAgent {
	systemPrompt := `You are a helpful AI assistant that can use tools to help answer questions.

When responding, follow this pattern:
1. Thought: Think about what you need to do
2. Action: If you need to use a tool, specify which tool and with what parameters
3. Observation: Based on the tool result, think about what it means
4. Answer: Provide the final answer to the user

If you don't need tools, just provide a direct answer.

Example format:
Thought: I need to check the weather in New York.
Action: Use get_weather tool with location "New York"
Observation: The weather is sunny and 25°C.
Answer: The current weather in New York is sunny with a temperature of 25°C.`

	agent := NewSimpleAgent(name, systemPrompt)
	return &ReActAgent{
		SimpleAgent: agent,
		maxThoughts: 5,
	}
}

// Execute runs the ReAct agent with enhanced reasoning
func (r *ReActAgent) Execute(ctx context.Context, input string) (string, error) {
	// For now, use the simple agent's execute method
	// In a full implementation, this would implement the ReAct pattern
	// with iterative thinking, action, and observation cycles
	return r.SimpleAgent.Execute(ctx, input)
}

// SetMaxThoughts sets the maximum number of thinking iterations
func (r *ReActAgent) SetMaxThoughts(max int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.maxThoughts = max
}

// ChatAgent implements a conversational agent with memory
type ChatAgent struct {
	*SimpleAgent
	conversations map[string][]ai.ChatMessage
	maxHistory    int
}

// NewChatAgent creates a new chat agent
func NewChatAgent(name, systemPrompt string) *ChatAgent {
	agent := NewSimpleAgent(name, systemPrompt)
	return &ChatAgent{
		SimpleAgent:   agent,
		conversations: make(map[string][]ai.ChatMessage),
		maxHistory:    20,
	}
}

// Chat continues a conversation with the given session ID
func (c *ChatAgent) Chat(ctx context.Context, sessionID, input string) (string, error) {
	// Get tools list first (before acquiring lock)
	toolsList := c.SimpleAgent.ListTools()

	c.mu.Lock()
	defer c.mu.Unlock()

	// Get or create conversation history
	history, exists := c.conversations[sessionID]
	if !exists {
		history = []ai.ChatMessage{
			{Role: "system", Content: c.systemPrompt},
		}
	}

	// Add user message
	history = append(history, ai.ChatMessage{Role: "user", Content: input})

	// Trim history if too long
	if len(history) > c.maxHistory {
		// Keep system message and trim from the beginning
		systemMsg := history[0]
		history = append([]ai.ChatMessage{systemMsg}, history[len(history)-c.maxHistory+1:]...)
	}

	// Generate response
	req := &ai.CompletionRequest{
		Messages: history,
		Tools:    toolsList,
	}

	response, err := ai.Chat(ctx, req)
	if err != nil {
		return "", ai.WrapError(ai.ErrAgentExecutionFailed, "failed to execute chat agent", err)
	}

	// Add assistant response to history
	history = append(history, ai.ChatMessage{Role: "assistant", Content: response.Message.Content})
	c.conversations[sessionID] = history

	return response.Message.Content, nil
}

// ClearConversation clears the conversation history for a session
func (c *ChatAgent) ClearConversation(sessionID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.conversations, sessionID)
}

// GetConversationHistory returns the conversation history for a session
func (c *ChatAgent) GetConversationHistory(sessionID string) []ai.ChatMessage {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if history, exists := c.conversations[sessionID]; exists {
		// Return a copy to prevent external modification
		result := make([]ai.ChatMessage, len(history))
		copy(result, history)
		return result
	}

	return []ai.ChatMessage{}
}

// SetMaxHistory sets the maximum conversation history length
func (c *ChatAgent) SetMaxHistory(max int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.maxHistory = max
}
