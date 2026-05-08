package apollo

import (
	"context"
	"fmt"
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
// TestGenerateCopy_Blog
// ---------------------------------------------------------------------------

func TestGenerateCopy_Blog(t *testing.T) {
	blogResponse := `# 10 Tips for Better Marketing

Meta description: Discover 10 actionable marketing tips to grow your business.

## Introduction

Marketing is evolving fast. Here are ten tips to stay ahead.

## 1. Know Your Audience

Understanding your audience is the foundation of any campaign.

## 2. Create Compelling Content

Content is king. Make it valuable and engaging.

## Conclusion

Start implementing these tips today. Sign up for our newsletter to learn more.`

	mock := &mockProvider{response: blogResponse}
	a := New(WithProvider(mock))

	result, err := a.GenerateCopy(context.Background(), CopyRequest{
		Type:     TypeBlog,
		Brief:    "Write a blog post about marketing tips",
		Tone:     "professional",
		Audience: "small business owners",
		Constraints: Constraints{
			Keywords: []string{"marketing", "tips", "business"},
		},
	})

	require.NoError(t, err)
	assert.Equal(t, TypeBlog, result.Type)
	assert.Contains(t, result.Content, "Marketing")
	assert.Greater(t, result.WordCount, 0)
	assert.Equal(t, "professional", result.Metadata.Tone)
	assert.NotEmpty(t, result.Metadata.ReadingLevel)
	assert.Greater(t, result.Metadata.SEOScore, 0)
}

// ---------------------------------------------------------------------------
// TestGenerateCopy_Social
// ---------------------------------------------------------------------------

func TestGenerateCopy_Social(t *testing.T) {
	socialResponse := `🚀 Excited to announce our new product! It's going to change the game.

#startup #launch #innovation

## Variants

### Variant 1: shorter
New product alert! Check it out 👀 #launch

### Variant 2: with emoji
🎉 BIG NEWS! We just launched something amazing! 🚀✨ #startup

### Variant 3: question hook
Ready for something that will change everything? We just launched it. 🔥 #innovation`

	mock := &mockProvider{response: socialResponse}
	a := New(WithProvider(mock))

	result, err := a.GenerateCopy(context.Background(), CopyRequest{
		Type:  TypeSocial,
		Brief: "Announce our new product launch",
		Tone:  "playful",
		Constraints: Constraints{
			Platform: "twitter",
		},
	})

	require.NoError(t, err)
	assert.Equal(t, TypeSocial, result.Type)
	assert.Contains(t, result.Content, "product")
	assert.Len(t, result.Variants, 3)
	assert.Equal(t, "shorter", result.Variants[0].Label)
}

// ---------------------------------------------------------------------------
// TestGenerateCopy_Email
// ---------------------------------------------------------------------------

func TestGenerateCopy_Email(t *testing.T) {
	emailResponse := `Subject: Don't Miss Our Summer Sale — 50% Off Everything

Preview: Shop our biggest sale of the year before it ends.

Hi there,

Summer is here, and so is our biggest sale! For a limited time, enjoy 50% off everything in our store.

Don't wait — this deal ends Sunday.

Shop Now: https://example.com/sale

Best,
The Team`

	mock := &mockProvider{response: emailResponse}
	a := New(WithProvider(mock))

	result, err := a.GenerateCopy(context.Background(), CopyRequest{
		Type:  TypeEmail,
		Brief: "Write a promotional email for our summer sale",
		Tone:  "urgent",
		Constraints: Constraints{
			CTAText: "Shop Now",
		},
	})

	require.NoError(t, err)
	assert.Equal(t, TypeEmail, result.Type)
	assert.Contains(t, result.Content, "Subject:")
	assert.Contains(t, result.Content, "50%")
}

// ---------------------------------------------------------------------------
// TestGenerateCopy_AllTypes
// ---------------------------------------------------------------------------

func TestGenerateCopy_AllTypes(t *testing.T) {
	for _, ct := range AllContentTypes() {
		t.Run(string(ct), func(t *testing.T) {
			mock := &mockProvider{response: fmt.Sprintf("Sample %s content. This is a test.", ct)}
			a := New(WithProvider(mock))

			result, err := a.GenerateCopy(context.Background(), CopyRequest{
				Type:  ct,
				Brief: fmt.Sprintf("Write a %s", ct),
			})

			require.NoError(t, err)
			assert.Equal(t, ct, result.Type)
			assert.Greater(t, result.WordCount, 0)
			assert.NotEmpty(t, result.Metadata.ReadingLevel)
		})
	}
}

// ---------------------------------------------------------------------------
// TestRefine
// ---------------------------------------------------------------------------

func TestRefine(t *testing.T) {
	original := &CopyResult{
		Content:   "Our product is great. Buy it now.",
		Type:      TypeAd,
		WordCount: 7,
		Metadata: CopyMetadata{
			Tone:         "casual",
			ReadingLevel: "easy",
		},
	}

	refinedResponse := "Our revolutionary product transforms your workflow. Experience the difference — try it free today."

	mock := &mockProvider{response: refinedResponse}
	a := New(WithProvider(mock))

	result, err := a.Refine(context.Background(), original, "Make it more compelling and add a free trial CTA")
	require.NoError(t, err)

	assert.NotEqual(t, original.Content, result.Content)
	assert.Contains(t, result.Content, "revolutionary")
	assert.Equal(t, TypeAd, result.Type)

	// Verify original is unchanged.
	assert.Equal(t, "Our product is great. Buy it now.", original.Content)
}

// ---------------------------------------------------------------------------
// TestRefine_Errors
// ---------------------------------------------------------------------------

func TestRefine_Errors(t *testing.T) {
	a := New(WithProvider(&mockProvider{response: "ok"}))

	t.Run("nil original", func(t *testing.T) {
		_, err := a.Refine(context.Background(), nil, "feedback")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "original")
	})

	t.Run("empty feedback", func(t *testing.T) {
		_, err := a.Refine(context.Background(), &CopyResult{Content: "x", Type: TypeBlog}, "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "feedback")
	})

	t.Run("no provider", func(t *testing.T) {
		noP := New()
		_, err := noP.Refine(context.Background(), &CopyResult{Content: "x", Type: TypeBlog}, "fix it")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "provider")
	})
}

// ---------------------------------------------------------------------------
// TestConstraints
// ---------------------------------------------------------------------------

func TestConstraints(t *testing.T) {
	t.Run("exceeds max words", func(t *testing.T) {
		mock := &mockProvider{response: strings.Repeat("word ", 200)}
		a := New(WithProvider(mock))

		result, err := a.GenerateCopy(context.Background(), CopyRequest{
			Type:  TypeBlog,
			Brief: "Write something",
			Constraints: Constraints{
				MaxWords: 50,
			},
		})

		require.NoError(t, err)
		// Should have a suggestion about exceeding max words.
		found := false
		for _, s := range result.Metadata.Suggestions {
			if strings.Contains(s, "exceeds") {
				found = true
				break
			}
		}
		assert.True(t, found, "expected suggestion about exceeding max words")
	})

	t.Run("below min words", func(t *testing.T) {
		mock := &mockProvider{response: "Short text."}
		a := New(WithProvider(mock))

		result, err := a.GenerateCopy(context.Background(), CopyRequest{
			Type:  TypeBlog,
			Brief: "Write something",
			Constraints: Constraints{
				MinWords: 500,
			},
		})

		require.NoError(t, err)
		found := false
		for _, s := range result.Metadata.Suggestions {
			if strings.Contains(s, "below") {
				found = true
				break
			}
		}
		assert.True(t, found, "expected suggestion about being below min words")
	})
}

// ---------------------------------------------------------------------------
// TestSEOScore
// ---------------------------------------------------------------------------

func TestSEOScore(t *testing.T) {
	t.Run("all keywords present", func(t *testing.T) {
		score := calculateSEOScore("marketing tips for your business growth", []string{"marketing", "tips", "business"})
		assert.Equal(t, 100, score)
	})

	t.Run("some keywords present", func(t *testing.T) {
		score := calculateSEOScore("marketing tips for your daily life", []string{"marketing", "tips", "business"})
		assert.Equal(t, 67, score)
	})

	t.Run("no keywords present", func(t *testing.T) {
		score := calculateSEOScore("hello world", []string{"marketing", "tips", "business"})
		assert.Equal(t, 0, score)
	})

	t.Run("empty keywords", func(t *testing.T) {
		score := calculateSEOScore("any text here", nil)
		assert.Equal(t, 0, score)
	})

	t.Run("case insensitive", func(t *testing.T) {
		score := calculateSEOScore("MARKETING TIPS for BUSINESS", []string{"marketing", "tips", "business"})
		assert.Equal(t, 100, score)
	})
}

// ---------------------------------------------------------------------------
// TestReadingLevel
// ---------------------------------------------------------------------------

func TestReadingLevel(t *testing.T) {
	t.Run("easy", func(t *testing.T) {
		text := "Short sentences work. They are easy. Reading is fun. Keep it simple."
		level := estimateReadingLevel(text)
		assert.Equal(t, "easy", level)
	})

	t.Run("moderate", func(t *testing.T) {
		// ~20 words per sentence
		text := "This is a moderately complex sentence that contains enough words to push the average into the moderate reading level range. Here is another sentence with a similar number of words to maintain the average in the moderate bracket."
		level := estimateReadingLevel(text)
		assert.Equal(t, "moderate", level)
	})

	t.Run("advanced", func(t *testing.T) {
		// One very long sentence >25 words
		text := "This extraordinarily complex and remarkably verbose sentence is designed specifically to push the average words per sentence well above the twenty-five word threshold that categorizes content as advanced reading level material in our estimation system."
		level := estimateReadingLevel(text)
		assert.Equal(t, "advanced", level)
	})

	t.Run("empty", func(t *testing.T) {
		level := estimateReadingLevel("")
		assert.Equal(t, "easy", level)
	})
}

// ---------------------------------------------------------------------------
// TestExtractContent
// ---------------------------------------------------------------------------

func TestExtractContent(t *testing.T) {
	t.Run("plain text", func(t *testing.T) {
		got := extractContent("Hello world")
		assert.Equal(t, "Hello world", got)
	})

	t.Run("markdown fenced", func(t *testing.T) {
		got := extractContent("```markdown\n# Title\n\nBody text.\n```")
		assert.Equal(t, "# Title\n\nBody text.", got)
	})

	t.Run("bare code fence", func(t *testing.T) {
		got := extractContent("```\nSome content\n```")
		assert.Equal(t, "Some content", got)
	})

	t.Run("html fenced", func(t *testing.T) {
		got := extractContent("```html\n<h1>Title</h1>\n```")
		assert.Equal(t, "<h1>Title</h1>", got)
	})

	t.Run("whitespace trimming", func(t *testing.T) {
		got := extractContent("  \n  Hello  \n  ")
		assert.Equal(t, "Hello", got)
	})

	t.Run("no fence passthrough", func(t *testing.T) {
		input := "# Blog Post\n\nThis is content without any fences."
		got := extractContent(input)
		assert.Equal(t, input, got)
	})
}

// ---------------------------------------------------------------------------
// TestExtractVariants
// ---------------------------------------------------------------------------

func TestExtractVariants(t *testing.T) {
	content := `Main content here.

## Variants

### Variant 1: shorter
Short version of the post.

### Variant 2: with emoji
🚀 Emoji version! ✨

### Variant 3: question hook
Have you tried this? Check it out.`

	variants := extractVariants(content)
	require.Len(t, variants, 3)
	assert.Equal(t, "shorter", variants[0].Label)
	assert.Contains(t, variants[0].Content, "Short version")
	assert.Equal(t, "with emoji", variants[1].Label)
	assert.Contains(t, variants[1].Content, "🚀")
	assert.Equal(t, "question hook", variants[2].Label)
}

// ---------------------------------------------------------------------------
// TestNewWithOptions
// ---------------------------------------------------------------------------

func TestNewWithOptions(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		a := New()
		assert.Nil(t, a.provider)
		assert.Nil(t, a.hestia)
		assert.Empty(t, a.model)
	})

	t.Run("with provider", func(t *testing.T) {
		mock := &mockProvider{}
		a := New(WithProvider(mock))
		assert.Equal(t, mock, a.provider)
	})

	t.Run("with model", func(t *testing.T) {
		a := New(WithModel("claude-3-opus"))
		assert.Equal(t, "claude-3-opus", a.model)
	})

	t.Run("all options", func(t *testing.T) {
		mock := &mockProvider{}
		a := New(
			WithProvider(mock),
			WithModel("gpt-4"),
		)
		assert.Equal(t, mock, a.provider)
		assert.Equal(t, "gpt-4", a.model)
	})

	t.Run("model passed to provider", func(t *testing.T) {
		mock := &mockProvider{response: "Hello."}
		a := New(WithProvider(mock), WithModel("custom-model"))

		_, err := a.GenerateCopy(context.Background(), CopyRequest{
			Type:  TypeHeadline,
			Brief: "Write headlines",
		})
		require.NoError(t, err)
		assert.Equal(t, "custom-model", mock.lastOpts.Model)
	})
}

// ---------------------------------------------------------------------------
// TestGenerateCopy_Errors
// ---------------------------------------------------------------------------

func TestGenerateCopy_Errors(t *testing.T) {
	t.Run("no provider", func(t *testing.T) {
		a := New()
		_, err := a.GenerateCopy(context.Background(), CopyRequest{
			Type:  TypeBlog,
			Brief: "Write something",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "provider")
	})

	t.Run("empty brief", func(t *testing.T) {
		a := New(WithProvider(&mockProvider{}))
		_, err := a.GenerateCopy(context.Background(), CopyRequest{
			Type: TypeBlog,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "brief")
	})

	t.Run("provider error", func(t *testing.T) {
		mock := &mockProvider{err: fmt.Errorf("API rate limit")}
		a := New(WithProvider(mock))
		_, err := a.GenerateCopy(context.Background(), CopyRequest{
			Type:  TypeBlog,
			Brief: "Write something",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "rate limit")
	})
}

// ---------------------------------------------------------------------------
// TestCountWords
// ---------------------------------------------------------------------------

func TestCountWords(t *testing.T) {
	assert.Equal(t, 0, countWords(""))
	assert.Equal(t, 1, countWords("hello"))
	assert.Equal(t, 5, countWords("one two three four five"))
	assert.Equal(t, 3, countWords("  spaced   out   words  "))
}

// ---------------------------------------------------------------------------
// TestExtractEmailSubject
// ---------------------------------------------------------------------------

func TestExtractEmailSubject(t *testing.T) {
	t.Run("standard subject", func(t *testing.T) {
		content := "Subject: Welcome to Our Platform\n\nHi there!"
		assert.Equal(t, "Welcome to Our Platform", extractEmailSubject(content))
	})

	t.Run("bold markdown subject", func(t *testing.T) {
		content := "**Subject:** Big Announcement\n\nBody."
		assert.Equal(t, "Big Announcement", extractEmailSubject(content))
	})

	t.Run("no subject", func(t *testing.T) {
		assert.Empty(t, extractEmailSubject("Just a regular email body"))
	})
}

// ---------------------------------------------------------------------------
// TestBuildSystemPrompt
// ---------------------------------------------------------------------------

func TestBuildSystemPrompt(t *testing.T) {
	t.Run("blog prompt includes SEO", func(t *testing.T) {
		prompt := buildSystemPrompt(CopyRequest{
			Type: TypeBlog,
			Tone: "professional",
			Constraints: Constraints{
				Keywords: []string{"marketing", "growth"},
			},
		})
		assert.Contains(t, prompt, "Blog Post")
		assert.Contains(t, prompt, "SEO")
		assert.Contains(t, prompt, "professional")
		assert.Contains(t, prompt, "marketing, growth")
	})

	t.Run("social prompt includes platform", func(t *testing.T) {
		prompt := buildSystemPrompt(CopyRequest{
			Type: TypeSocial,
			Constraints: Constraints{
				Platform: "twitter",
			},
		})
		assert.Contains(t, prompt, "TWITTER")
		assert.Contains(t, prompt, "280")
	})

	t.Run("email prompt includes guidelines", func(t *testing.T) {
		prompt := buildSystemPrompt(CopyRequest{Type: TypeEmail})
		assert.Contains(t, prompt, "Subject")
		assert.Contains(t, prompt, "Preview")
	})
}
