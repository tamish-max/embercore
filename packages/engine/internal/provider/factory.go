package provider

import (
	"fmt"
	"os"
)

// NewFromEnv creates a Provider based on environment variables:
//
//	EMBERCORE_PROVIDER  = "anthropic" (default) | "openai"
//	ANTHROPIC_API_KEY   = required if provider is anthropic
//	OPENAI_API_KEY      = required if provider is openai
//	EMBERCORE_MODEL     = optional model override
//	OPENAI_BASE_URL     = optional custom base URL for OpenAI-compatible APIs
func NewFromEnv() (Provider, error) {
	name := os.Getenv("EMBERCORE_PROVIDER")
	if name == "" {
		name = "anthropic"
	}

	switch name {
	case "anthropic":
		key := os.Getenv("ANTHROPIC_API_KEY")
		if key == "" {
			return nil, fmt.Errorf("provider: ANTHROPIC_API_KEY is required when EMBERCORE_PROVIDER=anthropic")
		}
		p, err := NewAnthropic(key)
		if err != nil {
			return nil, err
		}
		if m := os.Getenv("EMBERCORE_MODEL"); m != "" {
			p.model = m
		}
		return p, nil

	case "openai":
		key := os.Getenv("OPENAI_API_KEY")
		if key == "" {
			return nil, fmt.Errorf("provider: OPENAI_API_KEY is required when EMBERCORE_PROVIDER=openai")
		}
		var opts []OpenAIOption
		if base := os.Getenv("OPENAI_BASE_URL"); base != "" {
			opts = append(opts, WithBaseURL(base))
		}
		p, err := NewOpenAI(key, opts...)
		if err != nil {
			return nil, err
		}
		if m := os.Getenv("EMBERCORE_MODEL"); m != "" {
			p.model = m
		}
		return p, nil

	default:
		return nil, fmt.Errorf("provider: unknown EMBERCORE_PROVIDER=%q (supported: anthropic, openai)", name)
	}
}
