// Package apollo implements the copy/creative writing agent for Embercore.
// It generates marketing copy, blog posts, email sequences, social media
// posts, and other content using an LLM provider.
package apollo

// ContentType identifies the kind of content to generate.
type ContentType string

const (
	TypeBlog       ContentType = "blog"
	TypeEmail      ContentType = "email"
	TypeSocial     ContentType = "social"
	TypeHeadline   ContentType = "headline"
	TypeAd         ContentType = "ad"
	TypeLanding    ContentType = "landing-page"
	TypeNewsletter ContentType = "newsletter"
)

// AllContentTypes returns every supported content type.
func AllContentTypes() []ContentType {
	return []ContentType{
		TypeBlog, TypeEmail, TypeSocial, TypeHeadline,
		TypeAd, TypeLanding, TypeNewsletter,
	}
}

// CopyRequest describes what content to generate.
type CopyRequest struct {
	Type        ContentType // blog, email, social, headline, ad, landing-page, newsletter
	Brief       string      // what to write about
	Tone        string      // professional, casual, playful, urgent, inspirational
	Audience    string      // target audience description
	Constraints Constraints // word count, format, platform
	Context     []string    // additional context / reference material
}

// Constraints controls length, format, and SEO parameters.
type Constraints struct {
	MaxWords int
	MinWords int
	Platform string   // twitter, linkedin, instagram, facebook
	Format   string   // markdown, html, plain
	Keywords []string // SEO keywords to include
	CTAText  string   // call-to-action text
}

// CopyResult is the output of a generation or refinement call.
type CopyResult struct {
	Content   string
	Type      ContentType
	WordCount int
	Metadata  CopyMetadata
	Variants  []Variant // alternative versions
}

// CopyMetadata holds quality signals about the generated content.
type CopyMetadata struct {
	Tone         string
	ReadingLevel string   // "easy", "moderate", "advanced"
	SEOScore     int      // 0-100 based on keyword inclusion
	Suggestions  []string // improvement suggestions
}

// Variant is an alternative version of the generated content.
type Variant struct {
	Label   string // e.g. "shorter", "more casual", "with emoji"
	Content string
}
