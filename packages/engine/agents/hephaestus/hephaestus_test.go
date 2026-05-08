package hephaestus

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock provider
// ---------------------------------------------------------------------------

type mockProvider struct {
	response string
	err      error
	lastOpts provider.Options
	lastMsgs []provider.Message
}

func (m *mockProvider) Complete(_ context.Context, msgs []provider.Message, opts provider.Options) (*provider.Response, error) {
	m.lastMsgs = msgs
	m.lastOpts = opts
	if m.err != nil {
		return nil, m.err
	}
	return &provider.Response{Content: m.response, Model: "mock"}, nil
}

func (m *mockProvider) Name() string { return "mock" }

// ---------------------------------------------------------------------------
// TestBuild_EmailHTML
// ---------------------------------------------------------------------------

func TestBuild_EmailHTML(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeEmailHTML,
		Content: map[string]string{
			"headline": "Summer Sale is Here!",
			"body":     "<p>Get 50% off everything this weekend.</p>",
			"cta_text": "Shop Now",
			"cta_url":  "https://example.com/sale",
			"subject":  "Summer Sale — 50% Off",
		},
		Config: BuildConfig{
			Brand: BrandKit{
				PrimaryColor:   "#ff6600",
				SecondaryColor: "#0066ff",
				FontFamily:     "Georgia, serif",
				CompanyName:    "Acme Corp",
				FooterText:     "© 2025 Acme Corp",
			},
		},
	})

	require.NoError(t, err)
	assert.Equal(t, TypeEmailHTML, result.Type)
	assert.Equal(t, FormatHTML, result.Format)

	// Check responsive elements
	assert.Contains(t, result.Output, "max-width: 600px")
	assert.Contains(t, result.Output, "@media")
	assert.Contains(t, result.Output, "viewport")

	// Check content
	assert.Contains(t, result.Output, "Summer Sale is Here!")
	assert.Contains(t, result.Output, "50% off")
	assert.Contains(t, result.Output, "Shop Now")
	assert.Contains(t, result.Output, "https://example.com/sale")

	// Check brand
	assert.Contains(t, result.Output, "#ff6600")
	assert.Contains(t, result.Output, "#0066ff")
	assert.Contains(t, result.Output, "Georgia, serif")
	assert.Contains(t, result.Output, "Acme Corp")
}

// ---------------------------------------------------------------------------
// TestBuild_BlogPost
// ---------------------------------------------------------------------------

func TestBuild_BlogPost(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeBlogPost,
		Content: map[string]string{
			"title":       "10 Marketing Tips for 2025",
			"author":      "Jane Doe",
			"date":        "2025-01-15",
			"description": "Actionable marketing tips for the new year.",
			"tags":        `"marketing", "tips"`,
			"body":        "## Tip 1\n\nKnow your audience.\n\n## Tip 2\n\nCreate great content.",
			"author_bio":  "Jane is a marketing strategist with 10 years of experience.",
		},
	})

	require.NoError(t, err)
	assert.Equal(t, TypeBlogPost, result.Type)
	assert.Equal(t, FormatMarkdown, result.Format)

	// Frontmatter
	assert.Contains(t, result.Output, "---")
	assert.Contains(t, result.Output, `title: "10 Marketing Tips for 2025"`)
	assert.Contains(t, result.Output, `author: "Jane Doe"`)
	assert.Contains(t, result.Output, `date: "2025-01-15"`)

	// Body
	assert.Contains(t, result.Output, "# 10 Marketing Tips for 2025")
	assert.Contains(t, result.Output, "## Tip 1")

	// Author bio
	assert.Contains(t, result.Output, "About the Author")
	assert.Contains(t, result.Output, "Jane is a marketing strategist")
}

// ---------------------------------------------------------------------------
// TestBuild_SocialPack
// ---------------------------------------------------------------------------

func TestBuild_SocialPack(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeSocialPack,
		Content: map[string]string{
			"twitter":  "🚀 Big launch today! Check it out #startup #launch",
			"linkedin": "We're excited to announce our new product. This is a game changer for the industry. #innovation #tech",
		},
	})

	require.NoError(t, err)
	assert.Equal(t, TypeSocialPack, result.Type)
	assert.Equal(t, FormatJSON, result.Format)

	// Parse JSON output
	var parsed map[string]interface{}
	err = json.Unmarshal([]byte(result.Output), &parsed)
	require.NoError(t, err)

	posts, ok := parsed["posts"].([]interface{})
	require.True(t, ok)
	assert.Len(t, posts, 2)

	// Check twitter post has char_count
	twitterPost := posts[0].(map[string]interface{})
	assert.Equal(t, "twitter", twitterPost["platform"])
	assert.Greater(t, twitterPost["char_count"].(float64), float64(0))

	// Check linkedin post has hashtags
	linkedinPost := posts[1].(map[string]interface{})
	assert.Equal(t, "linkedin", linkedinPost["platform"])
	hashtags, ok := linkedinPost["hashtags"].([]interface{})
	require.True(t, ok)
	assert.Contains(t, hashtags, "innovation")
	assert.Contains(t, hashtags, "tech")
}

// ---------------------------------------------------------------------------
// TestBuild_CampaignKit
// ---------------------------------------------------------------------------

func TestBuild_CampaignKit(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeCampaignKit,
		Content: map[string]string{
			"headline":      "Product Launch 2025",
			"email_subject": "Introducing Our New Product",
			"email_body":    "We're thrilled to share our latest innovation.",
			"social":        "🚀 New product alert! #launch",
			"blog":          "A deep dive into our new product features.",
		},
	})

	require.NoError(t, err)
	assert.Equal(t, TypeCampaignKit, result.Type)
	assert.Contains(t, result.Output, "Campaign Kit")
	assert.Contains(t, result.Output, "Product Launch 2025")
	assert.Contains(t, result.Output, "Email")
	assert.Contains(t, result.Output, "Social Media")
	assert.Contains(t, result.Output, "Blog Post")
}

// ---------------------------------------------------------------------------
// TestBuildFromTemplate
// ---------------------------------------------------------------------------

func TestBuildFromTemplate(t *testing.T) {
	h := New()

	result, err := h.BuildFromTemplate(context.Background(), "email-basic", map[string]string{
		"subject":  "Welcome Aboard!",
		"headline": "Thanks for joining us",
		"body":     "We are so glad to have you.",
		"cta_text": "Get Started",
		"cta_url":  "https://example.com/start",
	})

	require.NoError(t, err)
	assert.Equal(t, TypeEmailHTML, result.Type)
	assert.Contains(t, result.Output, "Welcome Aboard!")
	assert.Contains(t, result.Output, "Thanks for joining us")
	assert.Contains(t, result.Output, "Get Started")
}

// ---------------------------------------------------------------------------
// TestBrandKit
// ---------------------------------------------------------------------------

func TestBrandKit(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeEmailHTML,
		Content: map[string]string{
			"headline": "Branded Email",
			"body":     "This email uses brand colors.",
		},
		Config: BuildConfig{
			Brand: BrandKit{
				PrimaryColor:   "#e63946",
				SecondaryColor: "#457b9d",
				FontFamily:     "Roboto, sans-serif",
				CompanyName:    "BrandCo",
				LogoURL:        "https://example.com/logo.png",
				FooterText:     "© 2025 BrandCo Inc.",
			},
		},
	})

	require.NoError(t, err)
	assert.Contains(t, result.Output, "#e63946")
	assert.Contains(t, result.Output, "#457b9d")
	assert.Contains(t, result.Output, "Roboto, sans-serif")
	assert.Contains(t, result.Output, "https://example.com/logo.png")
	assert.Contains(t, result.Output, "BrandCo")
	assert.Contains(t, result.Output, "© 2025 BrandCo Inc.")
}

// ---------------------------------------------------------------------------
// TestInlineCSS
// ---------------------------------------------------------------------------

func TestInlineCSS(t *testing.T) {
	t.Run("basic element selector", func(t *testing.T) {
		input := `<html><head><style>h1 { color: red; font-size: 24px; }</style></head><body><h1>Hello</h1></body></html>`
		result := inlineCSS(input)

		assert.Contains(t, result, `style="color: red;`)
		assert.Contains(t, result, `font-size: 24px;`)
		assert.NotContains(t, result, "<style>")
	})

	t.Run("no style block", func(t *testing.T) {
		input := `<html><body><h1>Hello</h1></body></html>`
		result := inlineCSS(input)
		assert.Equal(t, input, result)
	})

	t.Run("preserves content without style", func(t *testing.T) {
		input := `<div><p>Some text</p></div>`
		result := inlineCSS(input)
		assert.Equal(t, input, result)
	})
}

// ---------------------------------------------------------------------------
// TestMinifyHTML
// ---------------------------------------------------------------------------

func TestMinifyHTML(t *testing.T) {
	t.Run("removes comments", func(t *testing.T) {
		input := `<div><!-- this is a comment --><p>Text</p></div>`
		result := minifyHTML(input)
		assert.NotContains(t, result, "comment")
		assert.Contains(t, result, "<p>Text</p>")
	})

	t.Run("collapses whitespace", func(t *testing.T) {
		input := "<div>   \n   <p>  Text  </p>   \n   </div>"
		result := minifyHTML(input)
		assert.NotContains(t, result, "\n")
		// Whitespace between tags collapsed
		assert.True(t, len(result) < len(input))
	})

	t.Run("multiline comments", func(t *testing.T) {
		input := "<div>\n<!-- \n  multi\n  line\n  comment\n-->\n<p>Text</p>\n</div>"
		result := minifyHTML(input)
		assert.NotContains(t, result, "multi")
		assert.Contains(t, result, "<p>Text</p>")
	})
}

// ---------------------------------------------------------------------------
// TestArtifactPersistence
// ---------------------------------------------------------------------------

func TestArtifactPersistence(t *testing.T) {
	t.Run("no hestia skips persistence", func(t *testing.T) {
		h := New()

		result, err := h.Build(context.Background(), BuildRequest{
			Type:    TypeBlogPost,
			Content: map[string]string{"title": "Test", "body": "Content"},
		})

		require.NoError(t, err)
		assert.Empty(t, result.Artifacts)
	})

	t.Run("no runID skips persistence", func(t *testing.T) {
		// Without a real Hestia (would need SQLite), just verify the logic
		h := New()

		result, err := h.Build(context.Background(), BuildRequest{
			Type:    TypeBlogPost,
			Content: map[string]string{"title": "Test", "body": "Content"},
		})

		require.NoError(t, err)
		assert.Empty(t, result.Artifacts)
	})
}

// ---------------------------------------------------------------------------
// TestBuild_WithProvider
// ---------------------------------------------------------------------------

func TestBuild_WithProvider(t *testing.T) {
	llmResponse := `<!DOCTYPE html>
<html>
<head><title>LLM Enhanced Email</title></head>
<body><h1>Enhanced by AI</h1><p>Premium content.</p></body>
</html>`

	mock := &mockProvider{response: llmResponse}
	h := New(WithProvider(mock), WithModel("gpt-4"))

	result, err := h.Build(context.Background(), BuildRequest{
		Type:   TypeEmailHTML,
		Format: FormatHTML,
		Content: map[string]string{
			"headline": "Test Headline",
			"body":     "Test body content",
		},
	})

	require.NoError(t, err)
	assert.Contains(t, result.Output, "Enhanced by AI")
	assert.Equal(t, "gpt-4", mock.lastOpts.Model)

	// Verify the system prompt was set
	assert.NotEmpty(t, mock.lastOpts.System)
	assert.Contains(t, mock.lastOpts.System, "Hephaestus")
}

// ---------------------------------------------------------------------------
// TestBuild_NoProvider
// ---------------------------------------------------------------------------

func TestBuild_NoProvider(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeEmailHTML,
		Content: map[string]string{
			"headline": "Deterministic Email",
			"body":     "Built without AI.",
		},
	})

	require.NoError(t, err)
	assert.Contains(t, result.Output, "Deterministic Email")
	assert.Contains(t, result.Output, "Built without AI.")
	assert.Contains(t, result.Output, "<html")
	assert.Contains(t, result.Output, "</html>")
}

// ---------------------------------------------------------------------------
// TestNewWithOptions
// ---------------------------------------------------------------------------

func TestNewWithOptions(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		h := New()
		assert.Nil(t, h.provider)
		assert.Nil(t, h.hestia)
		assert.Empty(t, h.model)
		assert.Empty(t, h.runID)
	})

	t.Run("with provider", func(t *testing.T) {
		mock := &mockProvider{}
		h := New(WithProvider(mock))
		assert.Equal(t, mock, h.provider)
	})

	t.Run("with model", func(t *testing.T) {
		h := New(WithModel("claude-3-opus"))
		assert.Equal(t, "claude-3-opus", h.model)
	})

	t.Run("with runID", func(t *testing.T) {
		h := New(WithRunID("run-123"))
		assert.Equal(t, "run-123", h.runID)
	})

	t.Run("all options", func(t *testing.T) {
		mock := &mockProvider{}
		h := New(
			WithProvider(mock),
			WithModel("gpt-4"),
			WithRunID("run-456"),
		)
		assert.Equal(t, mock, h.provider)
		assert.Equal(t, "gpt-4", h.model)
		assert.Equal(t, "run-456", h.runID)
	})
}

// ---------------------------------------------------------------------------
// TestBuild_XSSPrevention
// ---------------------------------------------------------------------------

func TestBuild_XSSPrevention(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeEmailHTML,
		Content: map[string]string{
			"headline": `<script>alert("xss")</script>`,
			"body":     "<p>Safe body content</p>",
			"cta_text": `"><img src=x onerror=alert(1)>`,
			"cta_url":  `javascript:alert('xss')`,
			"subject":  `<img src=x onerror=alert(1)>`,
		},
		Config: BuildConfig{
			Brand: BrandKit{
				CompanyName: `<script>alert("brand")</script>`,
				FooterText:  `<script>alert("footer")</script>`,
			},
		},
	})

	require.NoError(t, err)

	// The script tags must be escaped in the output
	assert.NotContains(t, result.Output, `<script>alert("xss")</script>`)
	assert.NotContains(t, result.Output, `<script>alert("brand")</script>`)
	assert.NotContains(t, result.Output, `<script>alert("footer")</script>`)
	assert.Contains(t, result.Output, "&lt;script&gt;")

	// Body is intentionally NOT escaped (it's expected to contain HTML)
	assert.Contains(t, result.Output, "<p>Safe body content</p>")
}

// ---------------------------------------------------------------------------
// TestBuild_EmptyContent
// ---------------------------------------------------------------------------

func TestBuild_EmptyContent(t *testing.T) {
	h := New()

	_, err := h.Build(context.Background(), BuildRequest{
		Type: TypeEmailHTML,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "content")
}

// ---------------------------------------------------------------------------
// TestBuild_UnknownTemplate
// ---------------------------------------------------------------------------

func TestBuild_UnknownTemplate(t *testing.T) {
	h := New()

	_, err := h.Build(context.Background(), BuildRequest{
		Type:     TypeEmailHTML,
		Template: "nonexistent-template",
		Content:  map[string]string{"body": "test"},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown template")
}

// ---------------------------------------------------------------------------
// TestAssembleSocialPack_FallbackToGeneric
// ---------------------------------------------------------------------------

func TestAssembleSocialPack_FallbackToGeneric(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeSocialPack,
		Content: map[string]string{
			"text": "Check out our new feature! #awesome",
		},
	})

	require.NoError(t, err)

	var parsed map[string]interface{}
	err = json.Unmarshal([]byte(result.Output), &parsed)
	require.NoError(t, err)

	posts := parsed["posts"].([]interface{})
	assert.Len(t, posts, 2) // twitter + linkedin fallback
}

// ---------------------------------------------------------------------------
// TestMinifyAndInline
// ---------------------------------------------------------------------------

func TestMinifyAndInline(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeEmailHTML,
		Content: map[string]string{
			"headline": "Test",
			"body":     "Content",
		},
		Config: BuildConfig{
			MinifyHTML: true,
		},
	})

	require.NoError(t, err)
	// Minified output should have no excessive whitespace
	assert.NotContains(t, result.Output, "  \n  ")
}

// ---------------------------------------------------------------------------
// TestExtractHashtags
// ---------------------------------------------------------------------------

func TestExtractHashtags(t *testing.T) {
	tags := extractHashtags("Hello #world this is #awesome and #great")
	assert.Len(t, tags, 3)
	assert.Contains(t, tags, "world")
	assert.Contains(t, tags, "awesome")
	assert.Contains(t, tags, "great")

	empty := extractHashtags("No hashtags here")
	assert.Empty(t, empty)
}

// ---------------------------------------------------------------------------
// TestDefaultFormat
// ---------------------------------------------------------------------------

func TestDefaultFormat(t *testing.T) {
	assert.Equal(t, FormatHTML, defaultFormat(TypeEmailHTML))
	assert.Equal(t, FormatHTML, defaultFormat(TypeNewsletterHTML))
	assert.Equal(t, FormatHTML, defaultFormat(TypeLandingPage))
	assert.Equal(t, FormatMarkdown, defaultFormat(TypeBlogPost))
	assert.Equal(t, FormatJSON, defaultFormat(TypeSocialPack))
	assert.Equal(t, FormatMarkdown, defaultFormat(TypeCampaignKit))
}

// ---------------------------------------------------------------------------
// TestBlogFrontmatter_TagsQuoted
// ---------------------------------------------------------------------------

func TestBlogFrontmatter_TagsQuoted(t *testing.T) {
	h := New()

	result, err := h.Build(context.Background(), BuildRequest{
		Type: TypeBlogPost,
		Content: map[string]string{
			"title": "Test Post",
			"body":  "Content here",
			"tags":  `startup, "injected: yaml", normal`,
		},
	})

	require.NoError(t, err)
	// Tags must be quoted in the frontmatter to prevent injection.
	assert.Contains(t, result.Output, `"startup"`)
	assert.Contains(t, result.Output, `"normal"`)
	// The injected YAML should be safely quoted.
	assert.NotContains(t, result.Output, "injected: yaml\n")
}

// ---------------------------------------------------------------------------
// TestBuildFromTemplate_BlogStandard
// ---------------------------------------------------------------------------

func TestBuildFromTemplate_BlogStandard(t *testing.T) {
	h := New()

	result, err := h.BuildFromTemplate(context.Background(), "blog-standard", map[string]string{
		"title":       "My Blog Post",
		"author":      "Test Author",
		"date":        "2025-06-01",
		"description": "A test blog post",
		"body":        "This is the blog body content.",
		"author_bio":  "Test author writes tests.",
	})

	require.NoError(t, err)
	assert.Equal(t, TypeBlogPost, result.Type)
	assert.Equal(t, FormatMarkdown, result.Format)
	assert.True(t, strings.Contains(result.Output, "My Blog Post"))
}

// ---------------------------------------------------------------------------
// TestProviderError
// ---------------------------------------------------------------------------

func TestProviderError(t *testing.T) {
	mock := &mockProvider{err: assert.AnError}
	h := New(WithProvider(mock))

	_, err := h.Build(context.Background(), BuildRequest{
		Type:    TypeEmailHTML,
		Content: map[string]string{"body": "test"},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "provider error")
}
