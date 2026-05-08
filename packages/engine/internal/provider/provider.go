// Package provider defines a unified LLM provider interface and concrete
// implementations for Anthropic and OpenAI-compatible APIs. It enables
// BYOK (bring-your-own-key) usage across multiple model providers.
package provider

import "context"

// Message represents a single chat message.
type Message struct {
	Role    string `json:"role"`    // "user", "assistant", "system"
	Content string `json:"content"`
}

// Options controls completion behaviour. Zero values use provider defaults.
type Options struct {
	Model       string   `json:"model,omitempty"`
	MaxTokens   int      `json:"max_tokens,omitempty"`
	Temperature float64  `json:"temperature,omitempty"`
	System      string   `json:"system,omitempty"`
	StopSeqs    []string `json:"stop_sequences,omitempty"`
}

// Usage tracks token consumption for a single completion.
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// Response is the unified result from any provider.
type Response struct {
	Content    string `json:"content"`
	Model      string `json:"model"`
	Usage      Usage  `json:"usage"`
	StopReason string `json:"stop_reason,omitempty"`
}

// Provider is the interface every LLM backend must implement.
type Provider interface {
	// Complete sends a chat completion request and blocks until done.
	Complete(ctx context.Context, messages []Message, opts Options) (*Response, error)
	// Name returns a human-readable provider identifier (e.g. "anthropic").
	Name() string
}
