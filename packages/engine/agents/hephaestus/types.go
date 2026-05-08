// Package hephaestus implements the builder/assembly agent for Embercore.
// It takes content from other agents and assembles it into final deliverables
// such as HTML emails, formatted blog posts, social media packages, and
// campaign bundles.
package hephaestus

// OutputType identifies the kind of deliverable to build.
type OutputType string

const (
	TypeEmailHTML      OutputType = "email-html"
	TypeBlogPost       OutputType = "blog-post"
	TypeSocialPack     OutputType = "social-pack"
	TypeCampaignKit    OutputType = "campaign-kit"
	TypeLandingPage    OutputType = "landing-page"
	TypeNewsletterHTML OutputType = "newsletter-html"
)

// OutputFormat specifies the format of the assembled output.
type OutputFormat string

const (
	FormatHTML      OutputFormat = "html"
	FormatMarkdown  OutputFormat = "markdown"
	FormatPlaintext OutputFormat = "plaintext"
	FormatJSON      OutputFormat = "json"
)

// BuildRequest describes what to assemble and how.
type BuildRequest struct {
	Type     OutputType        // what kind of deliverable
	Content  map[string]string // keyed content pieces (e.g. "headline": "...", "body": "...")
	Template string            // optional: template name or inline template
	Format   OutputFormat      // html, markdown, plaintext, json
	Assets   []Asset           // images, attachments
	Config   BuildConfig
}

// Asset represents an image, attachment, or logo to include.
type Asset struct {
	Name    string // human-readable name
	URL     string // URL or path to the asset
	AltText string // alt text for images
	Type    string // "image", "attachment", "logo"
}

// BuildConfig controls assembly behaviour.
type BuildConfig struct {
	Brand      BrandKit
	Responsive bool // generate responsive HTML
	Inline     bool // inline CSS for email
	MinifyHTML bool
}

// BrandKit holds brand identity values applied to outputs.
type BrandKit struct {
	PrimaryColor   string
	SecondaryColor string
	FontFamily     string
	LogoURL        string
	CompanyName    string
	FooterText     string
}

// BuildResult is the output of a Build or BuildFromTemplate call.
type BuildResult struct {
	Output    string        // the assembled content
	Format    OutputFormat  // format of the output
	Type      OutputType    // type of deliverable
	Artifacts []ArtifactRef // references to saved artifacts
	Warnings  []string      // any issues during assembly
}

// ArtifactRef is a lightweight reference to a persisted artifact.
type ArtifactRef struct {
	ID   string
	Name string
	Kind string
	Size int
}
