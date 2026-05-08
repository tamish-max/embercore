package provider

import (
	"context"
	"fmt"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

const defaultOpenAIModel = "gpt-4o"

// OpenAIOption configures the OpenAI provider.
type OpenAIOption func(*OpenAIProvider)

// WithBaseURL sets a custom base URL, enabling Ollama, LM Studio, vLLM, etc.
func WithBaseURL(url string) OpenAIOption {
	return func(p *OpenAIProvider) { p.baseURL = url }
}

// OpenAIProvider wraps the official openai-go SDK behind the Provider interface.
type OpenAIProvider struct {
	client  openai.Client
	model   string
	baseURL string
}

// NewOpenAI creates an OpenAIProvider. Returns an error if apiKey is empty.
func NewOpenAI(apiKey string, opts ...OpenAIOption) (*OpenAIProvider, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("provider/openai: OPENAI_API_KEY is required")
	}

	p := &OpenAIProvider{model: defaultOpenAIModel}
	for _, o := range opts {
		o(p)
	}

	clientOpts := []option.RequestOption{option.WithAPIKey(apiKey)}
	if p.baseURL != "" {
		clientOpts = append(clientOpts, option.WithBaseURL(p.baseURL))
	}
	p.client = openai.NewClient(clientOpts...)
	return p, nil
}

func (p *OpenAIProvider) Name() string { return "openai" }

// Complete sends a chat completion request via the OpenAI chat API.
func (p *OpenAIProvider) Complete(ctx context.Context, messages []Message, opts Options) (*Response, error) {
	model := p.model
	if opts.Model != "" {
		model = opts.Model
	}

	var chatMsgs []openai.ChatCompletionMessageParamUnion
	// Prepend system message from opts if provided.
	if opts.System != "" {
		chatMsgs = append(chatMsgs, openai.SystemMessage(opts.System))
	}
	for _, m := range messages {
		switch m.Role {
		case "system":
			chatMsgs = append(chatMsgs, openai.SystemMessage(m.Content))
		case "user":
			chatMsgs = append(chatMsgs, openai.UserMessage(m.Content))
		case "assistant":
			chatMsgs = append(chatMsgs, openai.AssistantMessage(m.Content))
		default:
			return nil, fmt.Errorf("provider/openai: unsupported role %q", m.Role)
		}
	}

	params := openai.ChatCompletionNewParams{
		Model:    model,
		Messages: chatMsgs,
	}

	if opts.MaxTokens > 0 {
		params.MaxCompletionTokens = openai.Int(int64(opts.MaxTokens))
	}

	if opts.Temperature > 0 {
		params.Temperature = openai.Float(opts.Temperature)
	}

	if len(opts.StopSeqs) > 0 {
		params.Stop = openai.ChatCompletionNewParamsStopUnion{
			OfStringArray: opts.StopSeqs,
		}
	}

	resp, err := p.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("provider/openai: %w", err)
	}

	content := ""
	stopReason := ""
	if len(resp.Choices) > 0 {
		content = resp.Choices[0].Message.Content
		stopReason = string(resp.Choices[0].FinishReason)
	}

	return &Response{
		Content: content,
		Model:   resp.Model,
		Usage: Usage{
			InputTokens:  int(resp.Usage.PromptTokens),
			OutputTokens: int(resp.Usage.CompletionTokens),
		},
		StopReason: stopReason,
	}, nil
}
