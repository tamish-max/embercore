package hephaestus

import (
	"fmt"
	"strings"
)

// buildSystemPrompt returns a system prompt for LLM-enhanced assembly.
func buildSystemPrompt(req BuildRequest) string {
	var b strings.Builder

	b.WriteString("You are Hephaestus, the builder/assembly agent for Embercore — an AI marketing engine.\n\n")
	b.WriteString("Your job is to take content pieces and assemble them into polished, production-ready deliverables.\n\n")

	switch req.Type {
	case TypeEmailHTML:
		b.WriteString(emailAssemblyGuidelines)
	case TypeBlogPost:
		b.WriteString(blogAssemblyGuidelines)
	case TypeSocialPack:
		b.WriteString(socialAssemblyGuidelines)
	case TypeCampaignKit:
		b.WriteString(campaignAssemblyGuidelines)
	case TypeLandingPage:
		b.WriteString(landingAssemblyGuidelines)
	case TypeNewsletterHTML:
		b.WriteString(newsletterAssemblyGuidelines)
	default:
		b.WriteString("Assemble the provided content into a polished deliverable.\n\n")
	}

	// Brand instructions
	if req.Config.Brand.CompanyName != "" || req.Config.Brand.PrimaryColor != "" {
		b.WriteString("## Brand Guidelines\n")
		if req.Config.Brand.CompanyName != "" {
			fmt.Fprintf(&b, "- Company: %s\n", req.Config.Brand.CompanyName)
		}
		if req.Config.Brand.PrimaryColor != "" {
			fmt.Fprintf(&b, "- Primary color: %s\n", req.Config.Brand.PrimaryColor)
		}
		if req.Config.Brand.SecondaryColor != "" {
			fmt.Fprintf(&b, "- Secondary color: %s\n", req.Config.Brand.SecondaryColor)
		}
		if req.Config.Brand.FontFamily != "" {
			fmt.Fprintf(&b, "- Font family: %s\n", req.Config.Brand.FontFamily)
		}
		b.WriteString("\n")
	}

	// Format instructions
	switch req.Format {
	case FormatHTML:
		b.WriteString("## Output Format\nReturn the assembled content as clean, valid HTML.\n\n")
	case FormatMarkdown:
		b.WriteString("## Output Format\nReturn the assembled content in Markdown format.\n\n")
	case FormatPlaintext:
		b.WriteString("## Output Format\nReturn the assembled content as plain text.\n\n")
	case FormatJSON:
		b.WriteString("## Output Format\nReturn the assembled content as valid JSON.\n\n")
	}

	return b.String()
}

const emailAssemblyGuidelines = `## Deliverable: HTML Email

Guidelines:
- Produce a responsive, single-column HTML email.
- Use inline CSS for maximum email client compatibility.
- Include a header with logo/company name, body content, CTA button, and footer.
- Use the provided content pieces for headline, body, and CTA.
- Ensure the HTML renders well on mobile (max-width: 600px).

`

const blogAssemblyGuidelines = `## Deliverable: Blog Post

Guidelines:
- Assemble a well-structured Markdown blog post.
- Include YAML frontmatter with title, author, date, and description.
- Use heading hierarchy (H1 for title, H2 for sections).
- Include an author bio section at the end if provided.

`

const socialAssemblyGuidelines = `## Deliverable: Social Media Package

Guidelines:
- Create platform-specific versions of the content.
- Twitter/X: Keep under 280 characters, include char count.
- LinkedIn: Professional tone, include relevant hashtags.
- Return as a JSON structure with platform-specific fields.

`

const campaignAssemblyGuidelines = `## Deliverable: Campaign Kit

Guidelines:
- Bundle multiple content types into a cohesive campaign package.
- Include email, social posts, and blog content as separate sections.
- Ensure consistent messaging and brand voice across all pieces.
- Return as a structured document with clear section delimiters.

`

const landingAssemblyGuidelines = `## Deliverable: Landing Page

Guidelines:
- Build a responsive HTML landing page.
- Include hero section, benefit blocks, social proof, and CTA.
- Use the brand kit for colours and typography.
- Optimise for conversion.

`

const newsletterAssemblyGuidelines = `## Deliverable: Newsletter HTML

Guidelines:
- Build a responsive HTML newsletter with multiple content sections.
- Include header, table of contents, content sections, and footer.
- Use the brand kit for consistent styling.
- Ensure email-client compatibility with inline CSS.

`
