package provider

import (
	"context"
	"fmt"
	"strings"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

const defaultAnthropicModel = "claude-sonnet-4-20250514"

// AnthropicProvider wraps the official Anthropic SDK behind the Provider interface.
type AnthropicProvider struct {
	client anthropic.Client
	model  string
}

// NewAnthropic creates an AnthropicProvider. Returns an error if apiKey is empty.
func NewAnthropic(apiKey string) (*AnthropicProvider, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("provider/anthropic: ANTHROPIC_API_KEY is required")
	}
	client := anthropic.NewClient(option.WithAPIKey(apiKey))
	return &AnthropicProvider{client: client, model: defaultAnthropicModel}, nil
}

// newAnthropicWithBaseURL is an internal constructor for testing against mock servers.
func newAnthropicWithBaseURL(apiKey, baseURL string) (*AnthropicProvider, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("provider/anthropic: ANTHROPIC_API_KEY is required")
	}
	client := anthropic.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL(baseURL),
	)
	return &AnthropicProvider{client: client, model: defaultAnthropicModel}, nil
}

func (p *AnthropicProvider) Name() string { return "anthropic" }

// Complete sends a chat completion request via the Anthropic messages API.
func (p *AnthropicProvider) Complete(ctx context.Context, messages []Message, opts Options) (*Response, error) {
	model := p.model
	if opts.Model != "" {
		model = opts.Model
	}

	maxTokens := int64(4096)
	if opts.MaxTokens > 0 {
		maxTokens = int64(opts.MaxTokens)
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: maxTokens,
	}

	if opts.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: opts.System}}
	}

	if opts.Temperature > 0 {
		params.Temperature = anthropic.Float(opts.Temperature)
	}

	if len(opts.StopSeqs) > 0 {
		params.StopSequences = opts.StopSeqs
	}

	// Map messages, pulling out system messages into the system param.
	var sdkMsgs []anthropic.MessageParam
	for _, m := range messages {
		switch m.Role {
		case "system":
			// Anthropic uses a top-level system param, not a system message.
			params.System = append(params.System, anthropic.TextBlockParam{Text: m.Content})
		case "user":
			sdkMsgs = append(sdkMsgs, anthropic.NewUserMessage(anthropic.NewTextBlock(m.Content)))
		case "assistant":
			sdkMsgs = append(sdkMsgs, anthropic.NewAssistantMessage(anthropic.NewTextBlock(m.Content)))
		default:
			return nil, fmt.Errorf("provider/anthropic: unsupported role %q", m.Role)
		}
	}
	params.Messages = sdkMsgs

	msg, err := p.client.Messages.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("provider/anthropic: %w", err)
	}

	var sb strings.Builder
	for _, block := range msg.Content {
		if block.Type == "text" {
			sb.WriteString(block.Text)
		}
	}

	return &Response{
		Content: sb.String(),
		Model:   string(msg.Model),
		Usage: Usage{
			InputTokens:  int(msg.Usage.InputTokens),
			OutputTokens: int(msg.Usage.OutputTokens),
		},
		StopReason: string(msg.StopReason),
	}, nil
}
