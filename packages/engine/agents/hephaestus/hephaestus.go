package hephaestus

import (
	"context"
	"fmt"
	"html/template"
	"log/slog"
	"strings"

	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/embercore-labs/embercore/packages/engine/internal/store"
)

// Hephaestus is the builder/assembly agent. It takes content from other agents
// and assembles it into final deliverables.
type Hephaestus struct {
	provider provider.Provider
	hestia   *hestia.Hestia
	model    string
	runID    string
}

// Option configures a Hephaestus instance.
type Option func(*Hephaestus)

// WithProvider sets the LLM provider for enhanced assembly.
func WithProvider(p provider.Provider) Option {
	return func(h *Hephaestus) { h.provider = p }
}

// WithHestia enables persistence via Hestia.
func WithHestia(h *hestia.Hestia) Option {
	return func(hp *Hephaestus) { hp.hestia = h }
}

// WithModel overrides the default model for completions.
func WithModel(m string) Option {
	return func(h *Hephaestus) { h.model = m }
}

// WithRunID sets the run ID for artifact persistence.
func WithRunID(id string) Option {
	return func(h *Hephaestus) { h.runID = id }
}

// New creates a Hephaestus agent with the given options.
func New(opts ...Option) *Hephaestus {
	h := &Hephaestus{}
	for _, o := range opts {
		o(h)
	}
	return h
}

// Build assembles a deliverable from content pieces. It tries in order:
// 1. Named template (if Template is set)
// 2. LLM-enhanced assembly (if provider is available)
// 3. Deterministic assembly using built-in assembler functions
func (h *Hephaestus) Build(ctx context.Context, req BuildRequest) (*BuildResult, error) {
	if req.Content == nil || len(req.Content) == 0 {
		return nil, fmt.Errorf("hephaestus: content must not be empty")
	}
	// Template and deterministic paths don't need a provider, but if
	// no template is set and no provider is available, we fall through
	// to deterministic assembly which is safe. Provider is only required
	// when the caller explicitly relies on LLM-enhanced assembly.

	slog.Debug("hephaestus: building deliverable",
		"type", string(req.Type),
		"format", string(req.Format),
		"template", req.Template,
	)

	var output string
	var warnings []string

	// 1. Try named template
	if req.Template != "" {
		tmplStr, ok := builtinTemplates[req.Template]
		if !ok {
			return nil, fmt.Errorf("hephaestus: unknown template %q", req.Template)
		}

		funcMap := template.FuncMap{
			"inc": func(i int) int { return i + 1 },
		}

		tmpl, err := template.New(req.Template).Funcs(funcMap).Parse(tmplStr)
		if err != nil {
			return nil, fmt.Errorf("hephaestus: template parse error: %w", err)
		}

		data := buildTemplateData(req)
		var buf strings.Builder
		if err := tmpl.Execute(&buf, data); err != nil {
			return nil, fmt.Errorf("hephaestus: template exec error: %w", err)
		}
		output = buf.String()
	} else if h.provider != nil {
		// 2. LLM-enhanced assembly
		slog.Debug("hephaestus: using LLM-enhanced assembly")
		systemPrompt := buildSystemPrompt(req)

		userMsg := formatContentForLLM(req)

		opts := provider.Options{
			System:      systemPrompt,
			Temperature: 0.3,
			MaxTokens:   4096,
		}
		if h.model != "" {
			opts.Model = h.model
		}

		resp, err := h.provider.Complete(ctx, []provider.Message{
			{Role: "user", Content: userMsg},
		}, opts)
		if err != nil {
			return nil, fmt.Errorf("hephaestus: provider error: %w", err)
		}
		output = resp.Content
	} else {
		// 3. Deterministic assembly
		slog.Debug("hephaestus: using deterministic assembly")
		output = h.deterministicAssemble(req)
		if output == "" {
			warnings = append(warnings, "no assembler available for this output type; returning raw content")
			output = joinContent(req.Content)
		}
	}

	// Apply post-processing
	if req.Config.Inline && (req.Type == TypeEmailHTML || req.Type == TypeNewsletterHTML || req.Format == FormatHTML) {
		output = inlineCSS(output)
	}
	if req.Config.MinifyHTML && (req.Format == FormatHTML || req.Type == TypeEmailHTML || req.Type == TypeNewsletterHTML || req.Type == TypeLandingPage) {
		output = minifyHTML(output)
	}

	// Determine format
	format := req.Format
	if format == "" {
		format = defaultFormat(req.Type)
	}

	result := &BuildResult{
		Output:   output,
		Format:   format,
		Type:     req.Type,
		Warnings: warnings,
	}

	// Persist artifacts via Hestia
	if h.hestia != nil && h.runID != "" {
		ref, err := h.persistArtifact(ctx, req, output)
		if err != nil {
			slog.Warn("hephaestus: failed to persist artifact", "error", err)
			result.Warnings = append(result.Warnings, fmt.Sprintf("artifact persistence failed: %v", err))
		} else {
			result.Artifacts = append(result.Artifacts, ref)
		}
	}

	return result, nil
}

// BuildFromTemplate is a convenience method that assembles content using a
// named built-in template.
func (h *Hephaestus) BuildFromTemplate(ctx context.Context, templateName string, data map[string]string) (*BuildResult, error) {
	req := BuildRequest{
		Template: templateName,
		Content:  data,
		Format:   FormatHTML,
	}

	// Infer type from template name
	switch templateName {
	case "email-basic":
		req.Type = TypeEmailHTML
	case "blog-standard":
		req.Type = TypeBlogPost
		req.Format = FormatMarkdown
	case "social-thread":
		req.Type = TypeSocialPack
		req.Format = FormatPlaintext
	}

	return h.Build(ctx, req)
}

// deterministicAssemble dispatches to the appropriate assembler function.
func (h *Hephaestus) deterministicAssemble(req BuildRequest) string {
	switch req.Type {
	case TypeEmailHTML, TypeNewsletterHTML:
		return assembleEmailHTML(req)
	case TypeBlogPost:
		return assembleBlogPost(req)
	case TypeSocialPack:
		return assembleSocialPack(req)
	case TypeCampaignKit:
		return assembleCampaignKit(req)
	default:
		return ""
	}
}

// assembleCampaignKit bundles multiple output types.
func assembleCampaignKit(req BuildRequest) string {
	var b strings.Builder

	b.WriteString("# Campaign Kit\n\n")

	if headline := req.Content["headline"]; headline != "" {
		b.WriteString(fmt.Sprintf("## Campaign: %s\n\n", headline))
	}

	// Email section
	if body := req.Content["email_body"]; body != "" {
		b.WriteString("## Email\n\n")
		if subject := req.Content["email_subject"]; subject != "" {
			b.WriteString(fmt.Sprintf("**Subject:** %s\n\n", subject))
		}
		b.WriteString(body)
		b.WriteString("\n\n")
	}

	// Social section
	if social := req.Content["social"]; social != "" {
		b.WriteString("## Social Media\n\n")
		b.WriteString(social)
		b.WriteString("\n\n")
	}

	// Blog section
	if blog := req.Content["blog"]; blog != "" {
		b.WriteString("## Blog Post\n\n")
		b.WriteString(blog)
		b.WriteString("\n\n")
	}

	// Generic body
	if body := req.Content["body"]; body != "" {
		b.WriteString("## Content\n\n")
		b.WriteString(body)
		b.WriteString("\n")
	}

	return b.String()
}

// persistArtifact saves the built output to Hestia and returns a reference.
func (h *Hephaestus) persistArtifact(ctx context.Context, req BuildRequest, output string) (ArtifactRef, error) {
	name := req.Content["title"]
	if name == "" {
		name = req.Content["headline"]
	}
	if name == "" {
		name = string(req.Type)
	}

	kind := string(req.Type)

	id, err := h.hestia.CreateArtifact(ctx, store.Artifact{
		RunID:   h.runID,
		Type:    kind,
		Name:    name,
		Content: output,
	})
	if err != nil {
		return ArtifactRef{}, fmt.Errorf("persist artifact: %w", err)
	}

	return ArtifactRef{
		ID:   id,
		Name: name,
		Kind: kind,
		Size: len(output),
	}, nil
}

// buildTemplateData converts a BuildRequest into a flat map for template execution.
func buildTemplateData(req BuildRequest) map[string]interface{} {
	data := make(map[string]interface{})

	// Copy all content keys, both raw and PascalCase versions
	for k, v := range req.Content {
		data[k] = v
		// Also add PascalCase version for template compatibility
		pascal := toPascalCase(k)
		data[pascal] = v
	}

	// Brand kit
	data["PrimaryColor"] = req.Config.Brand.PrimaryColor
	data["SecondaryColor"] = req.Config.Brand.SecondaryColor
	data["FontFamily"] = req.Config.Brand.FontFamily
	data["LogoURL"] = req.Config.Brand.LogoURL
	data["CompanyName"] = req.Config.Brand.CompanyName
	data["FooterText"] = req.Config.Brand.FooterText

	return data
}

// formatContentForLLM builds a user message from the request's content pieces.
func formatContentForLLM(req BuildRequest) string {
	var b strings.Builder
	b.WriteString("Assemble the following content pieces into a polished deliverable:\n\n")
	for k, v := range req.Content {
		fmt.Fprintf(&b, "## %s\n%s\n\n", k, v)
	}
	if len(req.Assets) > 0 {
		b.WriteString("## Assets\n")
		for _, a := range req.Assets {
			fmt.Fprintf(&b, "- %s (%s): %s\n", a.Name, a.Type, a.URL)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// joinContent concatenates all content values as a fallback.
func joinContent(content map[string]string) string {
	var parts []string
	for _, v := range content {
		parts = append(parts, v)
	}
	return strings.Join(parts, "\n\n")
}

// toPascalCase converts snake_case or lowercase keys to PascalCase.
// e.g. "cta_text" → "CTAText", "headline" → "Headline", "cta_url" → "CTAURL"
func toPascalCase(s string) string {
	parts := strings.Split(s, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		upper := strings.ToUpper(p)
		// Common abbreviations kept fully uppercase
		switch upper {
		case "URL", "CTA", "ID", "HTML", "CSS", "SEO", "API":
			b.WriteString(upper)
		default:
			b.WriteString(strings.ToUpper(p[:1]))
			b.WriteString(p[1:])
		}
	}
	return b.String()
}

// defaultFormat returns the expected output format for a given output type.
func defaultFormat(t OutputType) OutputFormat {
	switch t {
	case TypeEmailHTML, TypeNewsletterHTML, TypeLandingPage:
		return FormatHTML
	case TypeBlogPost:
		return FormatMarkdown
	case TypeSocialPack:
		return FormatJSON
	case TypeCampaignKit:
		return FormatMarkdown
	default:
		return FormatPlaintext
	}
}
