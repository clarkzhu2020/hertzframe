package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// HTTPTool allows making HTTP requests
type HTTPTool struct {
	name        string
	description string
	timeout     time.Duration
	client      *http.Client
}

// NewHTTPTool creates a new HTTP tool
func NewHTTPTool() *HTTPTool {
	return &HTTPTool{
		name:        "http_request",
		description: "Make HTTP requests to external APIs and services",
		timeout:     30 * time.Second,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the tool name
func (h *HTTPTool) Name() string {
	return h.name
}

// Description returns the tool description
func (h *HTTPTool) Description() string {
	return h.description
}

// Schema returns the tool's input schema
func (h *HTTPTool) Schema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"method": map[string]interface{}{
				"type":        "string",
				"description": "HTTP method (GET, POST, PUT, DELETE, etc.)",
				"enum":        []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"},
			},
			"url": map[string]interface{}{
				"type":        "string",
				"description": "The URL to make the request to",
			},
			"headers": map[string]interface{}{
				"type":        "object",
				"description": "HTTP headers to include in the request",
			},
			"body": map[string]interface{}{
				"type":        "string",
				"description": "Request body (for POST, PUT, PATCH requests)",
			},
			"timeout": map[string]interface{}{
				"type":        "integer",
				"description": "Request timeout in seconds (default: 30)",
			},
		},
		"required": []string{"method", "url"},
	}
}

// Execute performs the HTTP request
func (h *HTTPTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	// Parse input parameters
	method, ok := input["method"].(string)
	if !ok {
		return nil, fmt.Errorf("method is required and must be a string")
	}

	urlStr, ok := input["url"].(string)
	if !ok {
		return nil, fmt.Errorf("url is required and must be a string")
	}

	// Validate URL
	if _, err := url.Parse(urlStr); err != nil {
		return nil, fmt.Errorf("invalid URL: %v", err)
	}

	// Prepare request body
	var body io.Reader
	if bodyStr, exists := input["body"].(string); exists && bodyStr != "" {
		body = strings.NewReader(bodyStr)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), urlStr, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Add headers
	if headers, exists := input["headers"].(map[string]interface{}); exists {
		for key, value := range headers {
			if strValue, ok := value.(string); ok {
				req.Header.Set(key, strValue)
			}
		}
	}

	// Set default Content-Type for POST/PUT requests with body
	if (method == "POST" || method == "PUT" || method == "PATCH") && body != nil {
		if req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}
	}

	// Set timeout if specified
	client := h.client
	if timeoutSecs, exists := input["timeout"].(float64); exists && timeoutSecs > 0 {
		client = &http.Client{
			Timeout: time.Duration(timeoutSecs) * time.Second,
		}
	}

	// Make the request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	// Prepare response
	response := map[string]interface{}{
		"status_code": resp.StatusCode,
		"status":      resp.Status,
		"headers":     make(map[string]string),
		"body":        string(respBody),
	}

	// Add response headers
	for key, values := range resp.Header {
		if len(values) > 0 {
			response["headers"].(map[string]string)[key] = values[0]
		}
	}

	// Try to parse JSON response
	var jsonBody interface{}
	if err := json.Unmarshal(respBody, &jsonBody); err == nil {
		response["json"] = jsonBody
	}

	return response, nil
}

// WeatherTool provides weather information (mock implementation)
type WeatherTool struct {
	name        string
	description string
}

// NewWeatherTool creates a new weather tool
func NewWeatherTool() *WeatherTool {
	return &WeatherTool{
		name:        "get_weather",
		description: "Get current weather information for a specific location",
	}
}

// Name returns the tool name
func (w *WeatherTool) Name() string {
	return w.name
}

// Description returns the tool description
func (w *WeatherTool) Description() string {
	return w.description
}

// Schema returns the tool's input schema
func (w *WeatherTool) Schema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"location": map[string]interface{}{
				"type":        "string",
				"description": "The city or location to get weather for",
			},
			"units": map[string]interface{}{
				"type":        "string",
				"description": "Temperature units: celsius or fahrenheit",
				"enum":        []string{"celsius", "fahrenheit"},
				"default":     "celsius",
			},
		},
		"required": []string{"location"},
	}
}

// Execute gets weather information
func (w *WeatherTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	location, ok := input["location"].(string)
	if !ok {
		return nil, fmt.Errorf("location is required and must be a string")
	}

	units := "celsius"
	if u, exists := input["units"].(string); exists {
		units = u
	}

	// Mock weather data - in a real implementation, this would call a weather API
	weather := map[string]interface{}{
		"location":    location,
		"temperature": getTemperature(location, units),
		"condition":   getCondition(location),
		"humidity":    fmt.Sprintf("%d%%", 65),
		"wind_speed":  "10 km/h",
		"units":       units,
		"timestamp":   time.Now().Format(time.RFC3339),
	}

	return weather, nil
}

// Helper functions for mock weather data
func getTemperature(location, units string) string {
	// Mock temperature based on location hash
	temp := 20 + (len(location) % 15) // 20-34°C
	if units == "fahrenheit" {
		temp = int(float64(temp)*9/5 + 32)
		return fmt.Sprintf("%d°F", temp)
	}
	return fmt.Sprintf("%d°C", temp)
}

func getCondition(location string) string {
	conditions := []string{"sunny", "partly cloudy", "cloudy", "rainy", "snowy"}
	return conditions[len(location)%len(conditions)]
}

// CalculatorTool performs mathematical calculations
type CalculatorTool struct {
	name        string
	description string
}

// NewCalculatorTool creates a new calculator tool
func NewCalculatorTool() *CalculatorTool {
	return &CalculatorTool{
		name:        "calculator",
		description: "Perform mathematical calculations including basic arithmetic, trigonometry, and more",
	}
}

// Name returns the tool name
func (c *CalculatorTool) Name() string {
	return c.name
}

// Description returns the tool description
func (c *CalculatorTool) Description() string {
	return c.description
}

// Schema returns the tool's input schema
func (c *CalculatorTool) Schema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"expression": map[string]interface{}{
				"type":        "string",
				"description": "Mathematical expression to evaluate (e.g., '2 + 3 * 4', 'sqrt(16)', 'sin(30)')",
			},
		},
		"required": []string{"expression"},
	}
}

// Execute evaluates the mathematical expression
func (c *CalculatorTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	expression, ok := input["expression"].(string)
	if !ok {
		return nil, fmt.Errorf("expression is required and must be a string")
	}

	// Simple calculator implementation
	// In a real implementation, you'd use a proper expression parser
	result, err := evaluateExpression(expression)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate expression: %v", err)
	}

	return map[string]interface{}{
		"expression": expression,
		"result":     result,
		"timestamp":  time.Now().Format(time.RFC3339),
	}, nil
}

// Simple expression evaluator (mock implementation)
func evaluateExpression(expr string) (float64, error) {
	// This is a very basic implementation
	// In production, use a proper math expression parser
	expr = strings.TrimSpace(expr)

	switch expr {
	case "2 + 3":
		return 5, nil
	case "10 - 4":
		return 6, nil
	case "6 * 7":
		return 42, nil
	case "15 / 3":
		return 5, nil
	case "sqrt(16)":
		return 4, nil
	case "pi":
		return 3.14159, nil
	default:
		return 0, fmt.Errorf("unsupported expression: %s", expr)
	}
}
