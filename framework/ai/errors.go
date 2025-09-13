package ai

import (
	"fmt"
)

// AIError represents an AI service error
type AIError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details string    `json:"details,omitempty"`
}

// ErrorCode represents different types of AI errors
type ErrorCode int

const (
	// General errors
	ErrUnknown ErrorCode = iota
	ErrNotInitialized
	ErrInvalidConfig
	ErrInvalidInput

	// Model errors
	ErrModelNotFound
	ErrModelUnavailable
	ErrModelRateLimit
	ErrModelTimeout
	ErrInvalidModel

	// Tool errors
	ErrToolNotFound
	ErrToolExecutionFailed
	ErrInvalidToolSchema
	ErrToolTimeout

	// Agent errors
	ErrAgentNotFound
	ErrAgentExecutionFailed
	ErrAgentTimeout
	ErrMaxIterationsExceeded

	// Chain errors
	ErrChainNotFound
	ErrChainExecutionFailed
	ErrInvalidChainStep

	// Chat errors
	ErrChatSessionNotFound
	ErrInvalidMessage
	ErrContextTooLong
	ErrStreamingFailed

	// Authentication errors
	ErrInvalidAPIKey
	ErrAuthenticationFailed
	ErrQuotaExceeded
)

// Error implements the error interface
func (e *AIError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("AI Error [%s]: %s - %s", e.Code.String(), e.Message, e.Details)
	}
	return fmt.Sprintf("AI Error [%s]: %s", e.Code.String(), e.Message)
}

// String returns the string representation of ErrorCode
func (c ErrorCode) String() string {
	switch c {
	case ErrUnknown:
		return "UNKNOWN"
	case ErrNotInitialized:
		return "NOT_INITIALIZED"
	case ErrInvalidConfig:
		return "INVALID_CONFIG"
	case ErrInvalidInput:
		return "INVALID_INPUT"
	case ErrModelNotFound:
		return "MODEL_NOT_FOUND"
	case ErrModelUnavailable:
		return "MODEL_UNAVAILABLE"
	case ErrModelRateLimit:
		return "MODEL_RATE_LIMIT"
	case ErrModelTimeout:
		return "MODEL_TIMEOUT"
	case ErrInvalidModel:
		return "INVALID_MODEL"
	case ErrToolNotFound:
		return "TOOL_NOT_FOUND"
	case ErrToolExecutionFailed:
		return "TOOL_EXECUTION_FAILED"
	case ErrInvalidToolSchema:
		return "INVALID_TOOL_SCHEMA"
	case ErrToolTimeout:
		return "TOOL_TIMEOUT"
	case ErrAgentNotFound:
		return "AGENT_NOT_FOUND"
	case ErrAgentExecutionFailed:
		return "AGENT_EXECUTION_FAILED"
	case ErrAgentTimeout:
		return "AGENT_TIMEOUT"
	case ErrMaxIterationsExceeded:
		return "MAX_ITERATIONS_EXCEEDED"
	case ErrChainNotFound:
		return "CHAIN_NOT_FOUND"
	case ErrChainExecutionFailed:
		return "CHAIN_EXECUTION_FAILED"
	case ErrInvalidChainStep:
		return "INVALID_CHAIN_STEP"
	case ErrChatSessionNotFound:
		return "CHAT_SESSION_NOT_FOUND"
	case ErrInvalidMessage:
		return "INVALID_MESSAGE"
	case ErrContextTooLong:
		return "CONTEXT_TOO_LONG"
	case ErrStreamingFailed:
		return "STREAMING_FAILED"
	case ErrInvalidAPIKey:
		return "INVALID_API_KEY"
	case ErrAuthenticationFailed:
		return "AUTHENTICATION_FAILED"
	case ErrQuotaExceeded:
		return "QUOTA_EXCEEDED"
	default:
		return "UNKNOWN"
	}
}

// NewAIError creates a new AI error
func NewAIError(code ErrorCode, message string) *AIError {
	return &AIError{
		Code:    code,
		Message: message,
	}
}

// NewAIErrorWithDetails creates a new AI error with details
func NewAIErrorWithDetails(code ErrorCode, message, details string) *AIError {
	return &AIError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// IsAIError checks if an error is an AI error
func IsAIError(err error) bool {
	_, ok := err.(*AIError)
	return ok
}

// GetErrorCode extracts the error code from an AI error
func GetErrorCode(err error) ErrorCode {
	if aiErr, ok := err.(*AIError); ok {
		return aiErr.Code
	}
	return ErrUnknown
}

// WrapError wraps an error as an AI error
func WrapError(code ErrorCode, message string, err error) *AIError {
	if err == nil {
		return NewAIError(code, message)
	}
	return NewAIErrorWithDetails(code, message, err.Error())
}
