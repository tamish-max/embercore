package apollo

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
)

// Apollo is the copy/creative writing agent. It generates marketing copy,
// blog posts, email sequences, social media posts, and other content.
type Apollo struct {
	provider provider.Provider
	hestia   *hestia.Hestia
	model    string
}

// Option configures an Apollo instance.
type Option func(*Apollo)

// WithProvider sets the LLM provider.
func WithProvider(p provider.Provider) Option {
	return func(a *Apollo) { a.provider = p }
}

// WithHestia enables persistence via Hestia.
func WithHestia(h *hestia.Hestia) Option {
	return func(a *Apollo) { a.hestia = h }
}

// WithModel overrides the default model for completions.
func WithModel(m string) Option {
	return func(a *Apollo) { a.model = m }
}

// New creates an Apollo agent with the given options.
func New(opts ...Option) *Apollo {
	a := &Apollo{}
	for _, o := range opts {
		o(a)
	}
	return a
}

// GenerateCopy produces marketing content based on the request. It builds a
// specialised prompt, calls the LLM, and parses the response into a
// structured CopyResult with metadata and optional variants.
func (a *Apollo) GenerateCopy(ctx context.Context, req CopyRequest) (*CopyResult, error) {
	if a.provider == nil {
		return nil, fmt.Errorf("apollo: provider must not be nil")
	}
	if req.Brief == "" {
		return nil, fmt.Errorf("apollo: brief must not be empty")
	}

	systemPrompt := buildSystemPrompt(req)

	slog.Debug("apollo: generating copy",
		"type", string(req.Type),
		"tone", req.Tone,
		"audience", req.Audience,
	)

	opts := provider.Options{
		System:      systemPrompt,
		Temperature: 0.7,
		MaxTokens:   4096,
	}
	if a.model != "" {
		opts.Model = a.model
	}

	resp, err := a.provider.Complete(ctx, []provider.Message{
		{Role: "user", Content: req.Brief},
	}, opts)
	if err != nil {
		return nil, fmt.Errorf("apollo: provider error: %w", err)
	}

	return a.parseResponse(resp.Content, req), nil
}

// Refine takes existing copy and feedback, then generates an improved version.
// The original result is preserved; a new CopyResult is returned.
func (a *Apollo) Refine(ctx context.Context, original *CopyResult, feedback string) (*CopyResult, error) {
	if a.provider == nil {
		return nil, fmt.Errorf("apollo: provider must not be nil")
	}
	if original == nil {
		return nil, fmt.Errorf("apollo: original result must not be nil")
	}
	if feedback == "" {
		return nil, fmt.Errorf("apollo: feedback must not be empty")
	}

	slog.Debug("apollo: refining copy", "type", string(original.Type))

	userMsg := buildRefinePrompt(original.Content, feedback)

	opts := provider.Options{
		System:      "You are Apollo, the creative copywriting agent for Embercore. Revise the provided copy based on user feedback while maintaining quality and structure.",
		Temperature: 0.7,
		MaxTokens:   4096,
	}
	if a.model != "" {
		opts.Model = a.model
	}

	resp, err := a.provider.Complete(ctx, []provider.Message{
		{Role: "user", Content: userMsg},
	}, opts)
	if err != nil {
		return nil, fmt.Errorf("apollo: provider error: %w", err)
	}

	// Build a synthetic request to reuse parseResponse.
	req := CopyRequest{
		Type:        original.Type,
		Tone:        original.Metadata.Tone,
		Constraints: Constraints{Keywords: extractKeywordsFromResult(original)},
	}

	return a.parseResponse(resp.Content, req), nil
}

// parseResponse converts raw LLM output into a structured CopyResult.
func (a *Apollo) parseResponse(raw string, req CopyRequest) *CopyResult {
	content := extractContent(raw)
	cleanText := stripNonContent(content)
	wordCount := countWords(cleanText)

	result := &CopyResult{
		Content:   content,
		Type:      req.Type,
		WordCount: wordCount,
		Metadata: CopyMetadata{
			Tone:         req.Tone,
			ReadingLevel: estimateReadingLevel(cleanText),
			SEOScore:     calculateSEOScore(content, req.Constraints.Keywords),
			Suggestions:  generateSuggestions(req, wordCount),
		},
	}

	// Extract variants for content types that support them.
	if req.Type == TypeSocial || req.Type == TypeAd {
		result.Variants = extractVariants(content)
	}

	return result
}

// generateSuggestions produces improvement hints based on the request and result.
func generateSuggestions(req CopyRequest, wordCount int) []string {
	var suggestions []string

	if req.Constraints.MaxWords > 0 && wordCount > req.Constraints.MaxWords {
		suggestions = append(suggestions, fmt.Sprintf("Content exceeds maximum word count (%d > %d). Consider trimming.", wordCount, req.Constraints.MaxWords))
	}
	if req.Constraints.MinWords > 0 && wordCount < req.Constraints.MinWords {
		suggestions = append(suggestions, fmt.Sprintf("Content is below minimum word count (%d < %d). Consider expanding.", wordCount, req.Constraints.MinWords))
	}
	if len(req.Constraints.Keywords) > 0 {
		suggestions = append(suggestions, "Review keyword placement for natural integration.")
	}
	if req.Constraints.CTAText != "" {
		suggestions = append(suggestions, fmt.Sprintf("Ensure CTA %q is prominently placed.", req.Constraints.CTAText))
	}

	return suggestions
}

// extractKeywordsFromResult pulls keywords from an existing result's metadata
// for use in refinement scoring.
func extractKeywordsFromResult(r *CopyResult) []string {
	// Keywords aren't stored in CopyResult directly, so return nil.
	// The caller can override via the request if needed.
	return nil
}
