package chains

import (
	"context"
	"fmt"
	"sync"

	"hertzframe/framework/ai"
)

// SimpleChain implements a basic chain of operations
type SimpleChain struct {
	name  string
	steps []ai.ChainStep
	mu    sync.RWMutex
}

// NewSimpleChain creates a new simple chain
func NewSimpleChain(name string) *SimpleChain {
	return &SimpleChain{
		name:  name,
		steps: make([]ai.ChainStep, 0),
	}
}

// Name returns the chain name
func (c *SimpleChain) Name() string {
	return c.name
}

// Execute runs the chain with the given input
func (c *SimpleChain) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.steps) == 0 {
		return input, nil
	}

	current := input
	for i, step := range c.steps {
		result, err := step.Execute(ctx, current)
		if err != nil {
			return nil, ai.WrapError(ai.ErrChainExecutionFailed,
				fmt.Sprintf("step %d (%s) failed", i, step.Name()), err)
		}
		current = result
	}

	return current, nil
}

// AddStep adds a step to the chain
func (c *SimpleChain) AddStep(step ai.ChainStep) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.steps = append(c.steps, step)
	return nil
}

// GetSteps returns all steps in the chain
func (c *SimpleChain) GetSteps() []ai.ChainStep {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make([]ai.ChainStep, len(c.steps))
	copy(result, c.steps)
	return result
}

// RemoveStep removes a step by index
func (c *SimpleChain) RemoveStep(index int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if index < 0 || index >= len(c.steps) {
		return ai.NewAIError(ai.ErrInvalidChainStep, "step index out of range")
	}

	c.steps = append(c.steps[:index], c.steps[index+1:]...)
	return nil
}

// InsertStep inserts a step at the specified index
func (c *SimpleChain) InsertStep(index int, step ai.ChainStep) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if index < 0 || index > len(c.steps) {
		return ai.NewAIError(ai.ErrInvalidChainStep, "step index out of range")
	}

	c.steps = append(c.steps[:index], append([]ai.ChainStep{step}, c.steps[index:]...)...)
	return nil
}

// PromptStep executes a chat completion with a template
type PromptStep struct {
	name     string
	template string
	model    string
}

// NewPromptStep creates a new prompt step
func NewPromptStep(name, template string) *PromptStep {
	return &PromptStep{
		name:     name,
		template: template,
		model:    "default",
	}
}

// Name returns the step name
func (p *PromptStep) Name() string {
	return p.name
}

// Execute runs the prompt step
func (p *PromptStep) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	// Convert input to string representation
	inputStr := fmt.Sprintf("%v", input)

	// Replace placeholder in template
	prompt := p.template
	if inputStr != "" {
		prompt = fmt.Sprintf(p.template, inputStr)
	}

	// Execute chat completion
	req := &ai.CompletionRequest{
		Messages: []ai.ChatMessage{
			{Role: "user", Content: prompt},
		},
		Model: p.model,
	}

	response, err := ai.Chat(ctx, req)
	if err != nil {
		return nil, err
	}

	return response.Message.Content, nil
}

// SetModel sets the model to use for this step
func (p *PromptStep) SetModel(model string) {
	p.model = model
}

// TransformStep applies a transformation function to the input
type TransformStep struct {
	name        string
	transformer func(interface{}) (interface{}, error)
}

// NewTransformStep creates a new transform step
func NewTransformStep(name string, transformer func(interface{}) (interface{}, error)) *TransformStep {
	return &TransformStep{
		name:        name,
		transformer: transformer,
	}
}

// Name returns the step name
func (t *TransformStep) Name() string {
	return t.name
}

// Execute runs the transform step
func (t *TransformStep) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	return t.transformer(input)
}

// ToolStep executes a tool
type ToolStep struct {
	name     string
	toolName string
	params   map[string]interface{}
}

// NewToolStep creates a new tool step
func NewToolStep(name, toolName string, params map[string]interface{}) *ToolStep {
	return &ToolStep{
		name:     name,
		toolName: toolName,
		params:   params,
	}
}

// Name returns the step name
func (t *ToolStep) Name() string {
	return t.name
}

// Execute runs the tool step
func (t *ToolStep) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	tool, exists := ai.GetTool(t.toolName)
	if !exists {
		return nil, ai.NewAIError(ai.ErrToolNotFound, "tool not found: "+t.toolName)
	}

	// Merge input with predefined params
	params := make(map[string]interface{})
	for k, v := range t.params {
		params[k] = v
	}

	// If input is a map, merge it
	if inputMap, ok := input.(map[string]interface{}); ok {
		for k, v := range inputMap {
			params[k] = v
		}
	} else {
		// Otherwise, add input as a special parameter
		params["input"] = input
	}

	return tool.Execute(ctx, params)
}

// ConditionalChain executes different chains based on conditions
type ConditionalChain struct {
	name         string
	conditions   map[string]ConditionFunc
	chains       map[string]ai.Chain
	defaultChain ai.Chain
	mu           sync.RWMutex
}

// ConditionFunc evaluates whether a condition is met
type ConditionFunc func(interface{}) bool

// NewConditionalChain creates a new conditional chain
func NewConditionalChain(name string) *ConditionalChain {
	return &ConditionalChain{
		name:       name,
		conditions: make(map[string]ConditionFunc),
		chains:     make(map[string]ai.Chain),
	}
}

// Name returns the chain name
func (c *ConditionalChain) Name() string {
	return c.name
}

// Execute runs the conditional chain
func (c *ConditionalChain) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Check conditions in order
	for name, condition := range c.conditions {
		if condition(input) {
			if chain, exists := c.chains[name]; exists {
				return chain.Execute(ctx, input)
			}
		}
	}

	// Use default chain if no conditions match
	if c.defaultChain != nil {
		return c.defaultChain.Execute(ctx, input)
	}

	return input, nil
}

// AddCondition adds a condition and its corresponding chain
func (c *ConditionalChain) AddCondition(name string, condition ConditionFunc, chain ai.Chain) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.conditions[name] = condition
	c.chains[name] = chain
	return nil
}

// SetDefaultChain sets the default chain to execute when no conditions match
func (c *ConditionalChain) SetDefaultChain(chain ai.Chain) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.defaultChain = chain
}

// AddStep is not applicable for conditional chains
func (c *ConditionalChain) AddStep(step ai.ChainStep) error {
	return ai.NewAIError(ai.ErrInvalidChainStep, "conditional chains don't support direct steps")
}

// GetSteps returns empty slice for conditional chains
func (c *ConditionalChain) GetSteps() []ai.ChainStep {
	return []ai.ChainStep{}
}

// ParallelChain executes multiple chains in parallel and combines results
type ParallelChain struct {
	name     string
	chains   []ai.Chain
	combiner func([]interface{}) interface{}
	mu       sync.RWMutex
}

// NewParallelChain creates a new parallel chain
func NewParallelChain(name string, combiner func([]interface{}) interface{}) *ParallelChain {
	return &ParallelChain{
		name:     name,
		chains:   make([]ai.Chain, 0),
		combiner: combiner,
	}
}

// Name returns the chain name
func (p *ParallelChain) Name() string {
	return p.name
}

// Execute runs all chains in parallel
func (p *ParallelChain) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	p.mu.RLock()
	chains := make([]ai.Chain, len(p.chains))
	copy(chains, p.chains)
	p.mu.RUnlock()

	if len(chains) == 0 {
		return input, nil
	}

	results := make([]interface{}, len(chains))
	errors := make([]error, len(chains))
	done := make(chan int, len(chains))

	// Execute chains in parallel
	for i, chain := range chains {
		go func(index int, c ai.Chain) {
			result, err := c.Execute(ctx, input)
			results[index] = result
			errors[index] = err
			done <- index
		}(i, chain)
	}

	// Wait for all chains to complete
	for i := 0; i < len(chains); i++ {
		<-done
	}

	// Check for errors
	for i, err := range errors {
		if err != nil {
			return nil, ai.WrapError(ai.ErrChainExecutionFailed,
				fmt.Sprintf("parallel chain %d failed", i), err)
		}
	}

	// Combine results
	if p.combiner != nil {
		return p.combiner(results), nil
	}

	return results, nil
}

// AddChain adds a chain to execute in parallel
func (p *ParallelChain) AddChain(chain ai.Chain) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.chains = append(p.chains, chain)
	return nil
}

// AddStep is not applicable for parallel chains
func (p *ParallelChain) AddStep(step ai.ChainStep) error {
	return ai.NewAIError(ai.ErrInvalidChainStep, "parallel chains don't support direct steps")
}

// GetSteps returns empty slice for parallel chains
func (p *ParallelChain) GetSteps() []ai.ChainStep {
	return []ai.ChainStep{}
}
