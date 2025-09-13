# AI Integration Guide - Eino Framework

HertzFrame integrates CloudWeGo's Eino AI development framework to provide powerful AI capabilities including chat systems, agents, tools, and chains. This guide explains how to use AI features in your HertzFrame applications.

## Table of Contents
- [Overview](#overview)
- [Configuration](#configuration)
- [Basic Usage](#basic-usage)
- [AI Agents](#ai-agents)
- [Tools System](#tools-system)
- [Chain Processing](#chain-processing)
- [REST API](#rest-api)
- [Advanced Features](#advanced-features)
- [Examples](#examples)

## Overview

### What is Eino?

Eino is CloudWeGo's AI application development framework that provides:
- **Rich Components**: Chat models, tools, agents, and chains
- **Powerful Orchestration**: Graph-based AI workflow management
- **Stream Processing**: Real-time AI response handling
- **Type Safety**: Strong typing for Go applications
- **Extensibility**: Easy integration with existing systems

### HertzFrame Integration

HertzFrame integrates Eino to provide:
- **Simple API**: Easy-to-use facade for AI operations
- **REST Endpoints**: HTTP API for AI functionality
- **Built-in Tools**: Pre-configured useful tools
- **Agent System**: Ready-to-use AI agents
- **Configuration Management**: Environment-based AI settings

## Configuration

### Environment Variables

Configure AI settings in your `.env` file:

```bash
# AI Configuration (Eino Integration)
AI_DEFAULT_MODEL=gpt-3.5-turbo
AI_MODEL_PROVIDER=openai
AI_API_KEY=your-openai-api-key
AI_API_BASE=https://api.openai.com/v1
AI_TEMPERATURE=0.7
AI_MAX_TOKENS=2048
AI_SYSTEM_PROMPT="You are a helpful AI assistant."
AI_MAX_HISTORY=20
AI_STREAM_ENABLED=true
AI_AGENT_TIMEOUT=30
AI_MAX_ITERATIONS=10
AI_TOOLS_ENABLED=true
```

### Configuration Options

- **AI_DEFAULT_MODEL**: Default AI model to use
- **AI_MODEL_PROVIDER**: AI provider (openai, anthropic, etc.)
- **AI_API_KEY**: API key for the AI provider
- **AI_API_BASE**: Base URL for API requests
- **AI_TEMPERATURE**: Creativity level (0.0-1.0)
- **AI_MAX_TOKENS**: Maximum response length
- **AI_SYSTEM_PROMPT**: Default system instruction
- **AI_MAX_HISTORY**: Maximum conversation history
- **AI_STREAM_ENABLED**: Enable streaming responses
- **AI_AGENT_TIMEOUT**: Agent execution timeout (seconds)
- **AI_MAX_ITERATIONS**: Maximum agent thinking iterations
- **AI_TOOLS_ENABLED**: Enable tool usage

## Basic Usage

### 1. Simple Chat

```go
import "hertzframe/framework/ai"

// Simple chat
response, err := ai.SimpleChat(ctx, "Hello, how are you?")
if err != nil {
    log.Printf("Chat error: %v", err)
    return
}
fmt.Println("AI Response:", response)
```

### 2. Chat with System Prompt

```go
response, err := ai.ChatWithSystem(ctx, 
    "You are a helpful coding assistant.",
    "How do I implement a REST API in Go?")
```

### 3. Chat with History

```go
messages := ai.CreateConversation(
    ai.SystemMessage("You are a travel advisor."),
    ai.UserMessage("I want to visit Japan."),
    ai.AssistantMessage("Japan is a wonderful destination! What interests you most?"),
    ai.UserMessage("I love traditional culture and food."),
)

response, err := ai.ChatWithHistory(ctx, messages)
```

### 4. Advanced Chat Request

```go
req := &ai.CompletionRequest{
    Messages: []ai.ChatMessage{
        {Role: "system", Content: "You are a helpful assistant."},
        {Role: "user", Content: "Explain quantum computing."},
    },
    Model:       "gpt-4",
    Temperature: &temperature, // 0.3
    MaxTokens:   &maxTokens,   // 1000
    Stream:      false,
    Tools:       []string{"calculator", "get_weather"},
}

response, err := ai.Chat(ctx, req)
```

## AI Agents

### Built-in Agents

HertzFrame provides several pre-configured agents:

#### 1. Assistant Agent
General-purpose helpful assistant:

```go
response, err := ai.ExecuteAgent(ctx, "assistant", "What's the weather like?")
```

#### 2. ReAct Agent
Reasoning and Acting agent with tool access:

```go
response, err := ai.ExecuteAgent(ctx, "react_agent", 
    "Calculate the weather temperature in Celsius for Beijing and convert it to Fahrenheit")
```

#### 3. Chat Agent
Conversational agent with memory:

```go
// Get the agent
agent, exists := ai.GetAgent("chat_agent")
if !exists {
    log.Fatal("Chat agent not found")
}

chatAgent := agent.(*agents.ChatAgent)

// Start a conversation
response1, err := chatAgent.Chat(ctx, "session_123", "Hello, I'm planning a trip to Japan.")
response2, err := chatAgent.Chat(ctx, "session_123", "What's the best time to visit?")
response3, err := chatAgent.Chat(ctx, "session_123", "What about food recommendations?")
```

### Creating Custom Agents

```go
import "hertzframe/framework/ai/agents"

// Create a custom agent
customAgent := agents.NewSimpleAgent(
    "travel_advisor",
    "You are an expert travel advisor specializing in Asian destinations. Provide detailed, practical advice.",
)

// Add tools to the agent
if weatherTool, exists := ai.GetTool("get_weather"); exists {
    customAgent.AddTool(weatherTool)
}

// Register the agent
ai.RegisterAgent(customAgent)

// Use the agent
response, err := ai.ExecuteAgent(ctx, "travel_advisor", "Plan a 5-day trip to Tokyo.")
```

## Tools System

### Built-in Tools

#### 1. HTTP Tool
Make HTTP requests to external APIs:

```go
params := map[string]interface{}{
    "method": "GET",
    "url":    "https://api.github.com/users/octocat",
    "headers": map[string]interface{}{
        "User-Agent": "HertzFrame-AI",
    },
}

result, err := ai.GetTool("http_request").Execute(ctx, params)
```

#### 2. Weather Tool
Get weather information:

```go
params := map[string]interface{}{
    "location": "Tokyo",
    "units":    "celsius",
}

result, err := ai.GetTool("get_weather").Execute(ctx, params)
```

#### 3. Calculator Tool
Perform mathematical calculations:

```go
params := map[string]interface{}{
    "expression": "2 + 3 * 4",
}

result, err := ai.GetTool("calculator").Execute(ctx, params)
```

### Creating Custom Tools

```go
import "hertzframe/framework/ai"

type DatabaseTool struct {
    name        string
    description string
    db          *sql.DB
}

func NewDatabaseTool(db *sql.DB) *DatabaseTool {
    return &DatabaseTool{
        name:        "database_query",
        description: "Execute database queries and return results",
        db:          db,
    }
}

func (d *DatabaseTool) Name() string {
    return d.name
}

func (d *DatabaseTool) Description() string {
    return d.description
}

func (d *DatabaseTool) Schema() map[string]interface{} {
    return map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "query": map[string]interface{}{
                "type":        "string",
                "description": "SQL query to execute",
            },
        },
        "required": []string{"query"},
    }
}

func (d *DatabaseTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
    query, ok := input["query"].(string)
    if !ok {
        return nil, fmt.Errorf("query is required")
    }

    // Execute query and return results
    rows, err := d.db.QueryContext(ctx, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    // Process results...
    return "Query executed successfully", nil
}

// Register the tool
dbTool := NewDatabaseTool(database.GetDefaultConnection())
ai.RegisterTool(dbTool)
```

## Chain Processing

### Built-in Chains

#### 1. Q&A Chain
Simple question answering:

```go
result, err := ai.ExecuteChain(ctx, "qa_chain", "What is the capital of France?")
```

#### 2. Summary Chain
Text summarization:

```go
longText := "Lorem ipsum dolor sit amet, consectetur adipiscing elit..."
result, err := ai.ExecuteChain(ctx, "summary_chain", longText)
```

#### 3. Translation Chain
Text translation:

```go
result, err := ai.ExecuteChain(ctx, "translation_chain", "Bonjour, comment allez-vous?")
```

### Creating Custom Chains

```go
import "hertzframe/framework/ai/chains"

// Create a content analysis chain
analysisChain := chains.NewSimpleChain("content_analysis")

// Add analysis steps
analysisStep := chains.NewPromptStep("analyze", 
    "Analyze the following content for sentiment, topics, and key insights: %s")
analysisChain.AddStep(analysisStep)

// Add summary step
summaryStep := chains.NewPromptStep("summarize",
    "Based on the analysis, provide a concise summary: %s")
analysisChain.AddStep(summaryStep)

// Register the chain
ai.RegisterChain(analysisChain)

// Use the chain
content := "This is a great product! I love using it every day..."
result, err := ai.ExecuteChain(ctx, "content_analysis", content)
```

### Advanced Chain Types

#### Conditional Chain

```go
import "hertzframe/framework/ai/chains"

conditionalChain := chains.NewConditionalChain("smart_response")

// Add conditions
positiveChain := chains.NewSimpleChain("positive_response")
// ... configure positive chain

negativeChain := chains.NewSimpleChain("negative_response")
// ... configure negative chain

// Add conditions
conditionalChain.AddCondition("positive", func(input interface{}) bool {
    text := fmt.Sprintf("%v", input)
    return strings.Contains(strings.ToLower(text), "good") || 
           strings.Contains(strings.ToLower(text), "great")
}, positiveChain)

conditionalChain.AddCondition("negative", func(input interface{}) bool {
    text := fmt.Sprintf("%v", input)
    return strings.Contains(strings.ToLower(text), "bad") || 
           strings.Contains(strings.ToLower(text), "terrible")
}, negativeChain)

ai.RegisterChain(conditionalChain)
```

## REST API

### Chat Endpoints

#### Simple Chat
```bash
POST /api/v1/ai/simple-chat
Content-Type: application/json

{
    "message": "Hello, how are you?",
    "model": "gpt-3.5-turbo"
}
```

#### Advanced Chat
```bash
POST /api/v1/ai/chat
Content-Type: application/json

{
    "messages": [
        {"role": "system", "content": "You are a helpful assistant."},
        {"role": "user", "content": "Explain machine learning."}
    ],
    "model": "gpt-4",
    "temperature": 0.7,
    "max_tokens": 1000,
    "stream": false,
    "tools": ["calculator", "get_weather"]
}
```

### Agent Endpoints

#### List Agents
```bash
GET /api/v1/ai/agents
```

#### Execute Agent
```bash
POST /api/v1/ai/agents/react_agent/execute
Content-Type: application/json

{
    "input": "What's the weather in Tokyo and what clothes should I wear?",
    "context": {}
}
```

#### Chat with Agent
```bash
POST /api/v1/ai/agents/chat_agent/chat
Content-Type: application/json

{
    "session_id": "user_123",
    "message": "I'm planning a trip to Japan."
}
```

#### Clear Agent Session
```bash
DELETE /api/v1/ai/agents/chat_agent/sessions/user_123
```

### Tool Endpoints

#### List Tools
```bash
GET /api/v1/ai/tools
```

#### Execute Tool
```bash
POST /api/v1/ai/tools/get_weather/execute
Content-Type: application/json

{
    "parameters": {
        "location": "Tokyo",
        "units": "celsius"
    }
}
```

### Chain Endpoints

#### List Chains
```bash
GET /api/v1/ai/chains
```

#### Execute Chain
```bash
POST /api/v1/ai/chains/qa_chain/execute
Content-Type: application/json

{
    "input": "What is artificial intelligence?",
    "context": {}
}
```

### System Info
```bash
GET /api/v1/ai/info
```

## Advanced Features

### Stream Processing

```go
// Enable streaming in requests
req := &ai.CompletionRequest{
    Messages: messages,
    Stream:   true,
}

// Handle streaming response
response, err := ai.Chat(ctx, req)
```

### Error Handling

```go
response, err := ai.SimpleChat(ctx, "Hello")
if err != nil {
    if ai.IsAIError(err) {
        switch ai.GetErrorCode(err) {
        case ai.ErrModelNotFound:
            log.Println("Model not available")
        case ai.ErrRateLimit:
            log.Println("Rate limit exceeded")
        case ai.ErrInvalidAPIKey:
            log.Println("Invalid API key")
        default:
            log.Printf("AI error: %v", err)
        }
    } else {
        log.Printf("General error: %v", err)
    }
    return
}
```

### Configuration in Controllers

```go
func (uc *UserController) GetAIRecommendation(ctx context.Context, c *happ.RequestContext) {
    // Get user input
    var req struct {
        UserPreferences string `json:"preferences"`
    }
    c.BindAndValidate(&req)

    // Use AI to generate recommendations
    prompt := fmt.Sprintf("Based on these preferences: %s, recommend 3 suitable products.", 
        req.UserPreferences)
    
    response, err := ai.ExecuteAgent(ctx, "assistant", prompt)
    if err != nil {
        c.JSON(500, utils.H{"error": "Failed to get AI recommendation"})
        return
    }

    c.JSON(200, utils.H{
        "recommendation": response,
        "timestamp": time.Now(),
    })
}
```

## Examples

### Example 1: Customer Support Bot

```go
// Create a customer support agent
supportAgent := agents.NewChatAgent(
    "support_agent",
    `You are a helpful customer support agent for HertzFrame. 
    You can help users with technical questions, billing issues, and general inquiries.
    Always be polite and provide accurate information.`,
)

// Add tools for database lookup
supportAgent.AddTool(dbTool)
supportAgent.AddTool(httpTool)

ai.RegisterAgent(supportAgent)

// Use in API endpoint
func (sc *SupportController) ChatWithSupport(ctx context.Context, c *happ.RequestContext) {
    var req struct {
        SessionID string `json:"session_id"`
        Message   string `json:"message"`
    }
    c.BindAndValidate(&req)

    agent, _ := ai.GetAgent("support_agent")
    chatAgent := agent.(*agents.ChatAgent)
    
    response, err := chatAgent.Chat(ctx, req.SessionID, req.Message)
    if err != nil {
        c.JSON(500, utils.H{"error": "Support chat failed"})
        return
    }

    c.JSON(200, utils.H{"response": response})
}
```

### Example 2: Content Analysis Pipeline

```go
// Create content analysis chain
analysisChain := chains.NewSimpleChain("content_analysis")

// Sentiment analysis step
sentimentStep := chains.NewPromptStep("sentiment", 
    "Analyze the sentiment of this text (positive/negative/neutral): %s")
analysisChain.AddStep(sentimentStep)

// Topic extraction step
topicStep := chains.NewPromptStep("topics",
    "Extract the main topics from this text: %s")
analysisChain.AddStep(topicStep)

// Summary step
summaryStep := chains.NewPromptStep("summary",
    "Provide a brief summary: %s")
analysisChain.AddStep(summaryStep)

ai.RegisterChain(analysisChain)

// Use in content processing
func ProcessUserContent(content string) {
    result, err := ai.ExecuteChain(context.Background(), "content_analysis", content)
    if err != nil {
        log.Printf("Analysis failed: %v", err)
        return
    }
    
    fmt.Printf("Analysis result: %v\n", result)
}
```

### Example 3: Smart Data Processing

```go
// Create a tool for data processing
type DataProcessorTool struct {
    name string
}

func (d *DataProcessorTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
    data := input["data"].([]map[string]interface{})
    operation := input["operation"].(string)
    
    switch operation {
    case "summarize":
        return summarizeData(data), nil
    case "analyze":
        return analyzeData(data), nil
    default:
        return nil, fmt.Errorf("unknown operation: %s", operation)
    }
}

// Register and use
dataProcessor := &DataProcessorTool{name: "data_processor"}
ai.RegisterTool(dataProcessor)

// Create an agent that can process data
dataAgent := agents.NewReActAgent("data_analyst")
dataAgent.AddTool(dataProcessor)
dataAgent.AddTool(calculatorTool)

ai.RegisterAgent(dataAgent)

// Use for data analysis
result, err := ai.ExecuteAgent(ctx, "data_analyst", 
    "Analyze this sales data and provide insights on trends and performance")
```

## Best Practices

1. **Environment Management**: Always use environment variables for API keys and sensitive configuration
2. **Error Handling**: Implement proper error handling with specific AI error types
3. **Rate Limiting**: Be aware of API rate limits and implement backoff strategies
4. **Context Management**: Keep conversation history manageable to avoid token limits
5. **Tool Security**: Validate tool inputs and limit tool capabilities appropriately
6. **Performance**: Use streaming for long responses and caching for repeated queries
7. **Monitoring**: Log AI interactions for debugging and improvement
8. **Cost Management**: Monitor token usage and optimize prompts for efficiency

## Troubleshooting

### Common Issues

1. **API Key Issues**: Ensure your AI_API_KEY is set correctly
2. **Model Availability**: Check if the specified model is available in your region
3. **Rate Limits**: Implement exponential backoff for rate limit errors
4. **Context Length**: Monitor token usage to avoid context length errors
5. **Tool Execution**: Ensure tools have proper permissions and error handling

### Debug Mode

Enable debug logging to troubleshoot AI interactions:

```bash
LOG_LEVEL=debug
AI_DEBUG=true
```

---

The HertzFrame AI integration powered by Eino provides a comprehensive platform for building intelligent applications. Whether you need simple chat functionality, complex multi-step reasoning, or specialized AI agents, the framework provides the tools and abstractions needed to build production-ready AI features.