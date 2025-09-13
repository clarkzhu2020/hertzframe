package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"hertzframe/framework/ai"
	"hertzframe/framework/ai/agents"
	"hertzframe/framework/ai/chains"
	"hertzframe/framework/ai/tools"
)

// Example: AI System Usage with Eino Framework
func main() {
	fmt.Println("HertzFrame AI Integration Examples (Eino Framework)")
	fmt.Println("==================================================")

	// Initialize AI system
	config := &ai.Config{
		DefaultModel:  "gpt-3.5-turbo",
		ModelProvider: "openai",
		APIKey:        "mock-api-key",
		Temperature:   0.7,
		MaxTokens:     2048,
		SystemPrompt:  "You are a helpful AI assistant.",
		MaxHistory:    20,
		StreamEnabled: true,
		AgentTimeout:  30,
		MaxIterations: 10,
		ToolsEnabled:  true,
		EnabledTools:  []string{"http_request", "get_weather", "calculator"},
	}

	err := ai.InitializeFacade(config)
	if err != nil {
		log.Fatalf("Failed to initialize AI: %v", err)
	}

	// Register tools and agents
	setupAISystem()

	// Run examples
	runBasicChatExamples()
	runToolExamples()
	runAgentExamples()
	runChainExamples()

	fmt.Println("\n✅ AI integration examples completed!")
}

func setupAISystem() {
	// Register built-in tools
	ai.RegisterTool(tools.NewHTTPTool())
	ai.RegisterTool(tools.NewWeatherTool())
	ai.RegisterTool(tools.NewCalculatorTool())

	// Register agents
	assistant := agents.NewSimpleAgent("assistant",
		"You are a helpful AI assistant.")
	ai.RegisterAgent(assistant)

	reactAgent := agents.NewReActAgent("react_agent")
	if weatherTool, exists := ai.GetTool("get_weather"); exists {
		reactAgent.AddTool(weatherTool)
	}
	ai.RegisterAgent(reactAgent)

	chatAgent := agents.NewChatAgent("chat_agent",
		"You are a conversational AI assistant.")
	ai.RegisterAgent(chatAgent)

	// Register chains
	qaChain := chains.NewSimpleChain("qa_chain")
	qaStep := chains.NewPromptStep("answer", "Answer this question: %s")
	qaChain.AddStep(qaStep)
	ai.RegisterChain(qaChain)
}

func runBasicChatExamples() {
	fmt.Println("\n1. Basic Chat Examples:")
	ctx := context.Background()

	// Simple chat
	fmt.Println("📱 Simple Chat:")
	_, err := ai.SimpleChat(ctx, "Hello, how are you?")
	if err != nil {
		fmt.Printf("   ❌ Error: %v\n", err)
	} else {
		fmt.Printf("   🤖 Response: Mock AI response to greeting\n")
	}

	// Chat with system prompt
	fmt.Println("\n📱 Chat with System Prompt:")
	_, err = ai.ChatWithSystem(ctx,
		"You are a Go programming expert.",
		"How do I create a web server in Go?")
	if err != nil {
		fmt.Printf("   ❌ Error: %v\n", err)
	} else {
		fmt.Printf("   🤖 Response: Mock AI response about Go web servers\n")
	}
}

func runToolExamples() {
	fmt.Println("\n2. Tool Examples:")
	ctx := context.Background()

	// List tools
	fmt.Println("🔧 Available Tools:")
	toolNames := ai.ListTools()
	for _, name := range toolNames {
		if tool, exists := ai.GetTool(name); exists {
			fmt.Printf("   - %s: %s\n", tool.Name(), tool.Description())
		}
	}

	// Use weather tool
	fmt.Println("\n🌤️ Weather Tool Example:")
	if weatherTool, exists := ai.GetTool("get_weather"); exists {
		params := map[string]interface{}{
			"location": "Tokyo",
			"units":    "celsius",
		}

		result, err := weatherTool.Execute(ctx, params)
		if err != nil {
			fmt.Printf("   ❌ Error: %v\n", err)
		} else {
			fmt.Printf("   ✅ Weather data retrieved for Tokyo\n")
			if weatherData, ok := result.(map[string]interface{}); ok {
				fmt.Printf("   🌡️ Temperature: %v\n", weatherData["temperature"])
				fmt.Printf("   ☁️ Condition: %v\n", weatherData["condition"])
			}
		}
	}
}

func runAgentExamples() {
	fmt.Println("\n3. Agent Examples:")
	ctx := context.Background()

	// List agents
	fmt.Println("🤖 Available Agents:")
	agentNames := ai.ListAgents()
	for _, name := range agentNames {
		if agent, exists := ai.GetAgent(name); exists {
			fmt.Printf("   - %s (tools: %v)\n", agent.Name(), agent.ListTools())
		}
	}

	// Use assistant agent
	fmt.Println("\n🤖 Assistant Agent Example:")
	_, err := ai.ExecuteAgent(ctx, "assistant", "Explain machine learning.")
	if err != nil {
		fmt.Printf("   ❌ Error: %v\n", err)
	} else {
		fmt.Printf("   🤖 Response: Mock explanation of machine learning\n")
	}

	// Use chat agent
	fmt.Println("\n💬 Chat Agent Example:")
	if agent, exists := ai.GetAgent("chat_agent"); exists {
		if chatAgent, ok := agent.(*agents.ChatAgent); ok {
			sessionID := "demo_session"

			response1, err := chatAgent.Chat(ctx, sessionID, "Hi, I'm planning a vacation.")
			if err != nil {
				fmt.Printf("   ❌ Error: %v\n", err)
			} else {
				fmt.Printf("   💬 Chat 1: Mock response about vacation planning\n")
				_ = response1 // Use the response
			}

			response2, err := chatAgent.Chat(ctx, sessionID, "What about Japan?")
			if err != nil {
				fmt.Printf("   ❌ Error: %v\n", err)
			} else {
				fmt.Printf("   💬 Chat 2: Mock response about Japan travel\n")
				_ = response2 // Use the response
			}

			history := chatAgent.GetConversationHistory(sessionID)
			fmt.Printf("   📚 Conversation History: %d messages\n", len(history))
		}
	}
}

func runChainExamples() {
	fmt.Println("\n4. Chain Examples:")
	ctx := context.Background()

	// List chains
	fmt.Println("⛓️ Available Chains:")
	chainNames := ai.ListChains()
	for _, name := range chainNames {
		if chain, exists := ai.GetChain(name); exists {
			steps := chain.GetSteps()
			fmt.Printf("   - %s (%d steps)\n", chain.Name(), len(steps))
		}
	}

	// Use Q&A chain
	fmt.Println("\n❓ Q&A Chain Example:")
	result, err := ai.ExecuteChain(ctx, "qa_chain", "What is artificial intelligence?")
	if err != nil {
		fmt.Printf("   ❌ Error: %v\n", err)
	} else {
		fmt.Printf("   💡 Q&A Result: Mock answer about AI\n")
	}

	// Create custom chain
	fmt.Println("\n🔗 Custom Chain Example:")
	customChain := chains.NewSimpleChain("text_processing")

	upperStep := chains.NewTransformStep("uppercase", func(input interface{}) (interface{}, error) {
		if str, ok := input.(string); ok {
			return strings.ToUpper(str), nil
		}
		return input, nil
	})
	customChain.AddStep(upperStep)

	ai.RegisterChain(customChain)

	result, err = ai.ExecuteChain(ctx, "text_processing", "hello world")
	if err != nil {
		fmt.Printf("   ❌ Error: %v\n", err)
	} else {
		fmt.Printf("   🔗 Custom Chain Result: %v\n", result)
	}
}
