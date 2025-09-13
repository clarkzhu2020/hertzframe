package providers

import (
	"fmt"
	"hertzframe/framework/ai"
	"hertzframe/framework/ai/agents"
	"hertzframe/framework/ai/chains"
	"hertzframe/framework/ai/tools"
	"hertzframe/framework/config"
)

// AIServiceProvider provides AI services using Eino
type AIServiceProvider struct {
	config *config.Config
}

// NewAIServiceProvider creates a new AI service provider
func NewAIServiceProvider() *AIServiceProvider {
	return &AIServiceProvider{
		config: config.GetInstance(),
	}
}

// Register registers AI services
func (asp *AIServiceProvider) Register() error {
	// Create AI configuration from app config
	aiConfig := &ai.Config{
		DefaultModel:  asp.config.GetString("ai.default_model"),
		ModelProvider: asp.config.GetString("ai.model_provider"),
		APIKey:        asp.config.GetString("ai.api_key"),
		APIBase:       asp.config.GetString("ai.api_base"),
		Temperature:   asp.config.GetFloat64("ai.temperature"),
		MaxTokens:     asp.config.GetInt("ai.max_tokens"),
		SystemPrompt:  asp.config.GetString("ai.system_prompt"),
		MaxHistory:    asp.config.GetInt("ai.max_history"),
		StreamEnabled: asp.config.GetBool("ai.stream_enabled"),
		AgentTimeout:  asp.config.GetInt("ai.agent_timeout"),
		MaxIterations: asp.config.GetInt("ai.max_iterations"),
		ToolsEnabled:  asp.config.GetBool("ai.tools_enabled"),
		EnabledTools:  asp.config.GetStringSlice("ai.enabled_tools"),
	}

	// Initialize AI facade with configuration
	if err := ai.InitializeFacade(aiConfig); err != nil {
		return fmt.Errorf("failed to initialize AI facade: %v", err)
	}

	return nil
}

// Boot boots the AI service provider
func (asp *AIServiceProvider) Boot() error {
	// Register built-in tools
	if err := asp.registerBuiltinTools(); err != nil {
		return fmt.Errorf("failed to register builtin tools: %v", err)
	}

	// Register built-in agents
	if err := asp.registerBuiltinAgents(); err != nil {
		return fmt.Errorf("failed to register builtin agents: %v", err)
	}

	// Register built-in chains
	if err := asp.registerBuiltinChains(); err != nil {
		return fmt.Errorf("failed to register builtin chains: %v", err)
	}

	fmt.Println("AI service provider booted successfully")
	return nil
}

// registerBuiltinTools registers built-in tools
func (asp *AIServiceProvider) registerBuiltinTools() error {
	// Register HTTP tool
	httpTool := tools.NewHTTPTool()
	if err := ai.RegisterTool(httpTool); err != nil {
		return fmt.Errorf("failed to register HTTP tool: %v", err)
	}

	// Register weather tool
	weatherTool := tools.NewWeatherTool()
	if err := ai.RegisterTool(weatherTool); err != nil {
		return fmt.Errorf("failed to register weather tool: %v", err)
	}

	// Register calculator tool
	calculatorTool := tools.NewCalculatorTool()
	if err := ai.RegisterTool(calculatorTool); err != nil {
		return fmt.Errorf("failed to register calculator tool: %v", err)
	}

	return nil
}

// registerBuiltinAgents registers built-in agents
func (asp *AIServiceProvider) registerBuiltinAgents() error {
	// Register general assistant agent
	assistantAgent := agents.NewSimpleAgent(
		"assistant",
		"You are a helpful AI assistant. You can help users with various tasks, answer questions, and provide information.",
	)
	if err := ai.RegisterAgent(assistantAgent); err != nil {
		return fmt.Errorf("failed to register assistant agent: %v", err)
	}

	// Register ReAct agent with tools
	reactAgent := agents.NewReActAgent("react_agent")

	// Add tools to ReAct agent
	if httpTool, exists := ai.GetTool("http_request"); exists {
		reactAgent.AddTool(httpTool)
	}
	if weatherTool, exists := ai.GetTool("get_weather"); exists {
		reactAgent.AddTool(weatherTool)
	}
	if calculatorTool, exists := ai.GetTool("calculator"); exists {
		reactAgent.AddTool(calculatorTool)
	}

	if err := ai.RegisterAgent(reactAgent); err != nil {
		return fmt.Errorf("failed to register ReAct agent: %v", err)
	}

	// Register chat agent
	chatAgent := agents.NewChatAgent(
		"chat_agent",
		"You are a conversational AI assistant. You maintain context across the conversation and provide helpful, engaging responses.",
	)
	if err := ai.RegisterAgent(chatAgent); err != nil {
		return fmt.Errorf("failed to register chat agent: %v", err)
	}

	return nil
}

// registerBuiltinChains registers built-in chains
func (asp *AIServiceProvider) registerBuiltinChains() error {
	// Create a simple Q&A chain
	qaChain := chains.NewSimpleChain("qa_chain")

	// Add prompt step for Q&A
	promptStep := chains.NewPromptStep("answer", "Answer the following question concisely and accurately: %s")
	qaChain.AddStep(promptStep)

	if err := ai.RegisterChain(qaChain); err != nil {
		return fmt.Errorf("failed to register Q&A chain: %v", err)
	}

	// Create a summarization chain
	summaryChain := chains.NewSimpleChain("summary_chain")

	// Add prompt step for summarization
	summaryStep := chains.NewPromptStep("summarize", "Summarize the following text in 2-3 sentences: %s")
	summaryChain.AddStep(summaryStep)

	if err := ai.RegisterChain(summaryChain); err != nil {
		return fmt.Errorf("failed to register summary chain: %v", err)
	}

	// Create a translation chain
	translationChain := chains.NewSimpleChain("translation_chain")

	// Add prompt step for translation
	translateStep := chains.NewPromptStep("translate", "Translate the following text to English: %s")
	translationChain.AddStep(translateStep)

	if err := ai.RegisterChain(translationChain); err != nil {
		return fmt.Errorf("failed to register translation chain: %v", err)
	}

	return nil
}
