package apollo

import (
	"fmt"
	"strings"
)

// buildSystemPrompt returns a system prompt tailored to the content type,
// tone, audience, and constraints in the request.
func buildSystemPrompt(req CopyRequest) string {
	var b strings.Builder

	b.WriteString("You are Apollo, the creative copywriting agent for Embercore — an AI marketing engine.\n\n")

	// Content-type-specific guidelines.
	switch req.Type {
	case TypeBlog:
		b.WriteString(blogGuidelines)
	case TypeEmail:
		b.WriteString(emailGuidelines)
	case TypeSocial:
		b.WriteString(socialGuidelines(req.Constraints.Platform))
	case TypeHeadline:
		b.WriteString(headlineGuidelines)
	case TypeAd:
		b.WriteString(adGuidelines)
	case TypeLanding:
		b.WriteString(landingGuidelines)
	case TypeNewsletter:
		b.WriteString(newsletterGuidelines)
	default:
		b.WriteString("Write high-quality marketing copy based on the brief.\n\n")
	}

	// Tone.
	if req.Tone != "" {
		fmt.Fprintf(&b, "## Tone\nWrite in a %s tone.\n\n", req.Tone)
	}

	// Audience.
	if req.Audience != "" {
		fmt.Fprintf(&b, "## Target Audience\n%s\n\n", req.Audience)
	}

	// Constraints.
	writeConstraints(&b, req.Constraints)

	// Additional context.
	if len(req.Context) > 0 {
		b.WriteString("## Reference Material\n")
		for _, c := range req.Context {
			fmt.Fprintf(&b, "- %s\n", c)
		}
		b.WriteString("\n")
	}

	// Variant instructions.
	b.WriteString(variantInstructions(req.Type))

	// Output format instructions.
	b.WriteString(outputFormatInstructions(req.Constraints.Format))

	return b.String()
}

// buildRefinePrompt creates a user message for the Refine flow.
func buildRefinePrompt(original string, feedback string) string {
	return fmt.Sprintf(`Here is the original copy:

---
%s
---

Please revise the copy based on this feedback:
%s

Return the revised version following the same output format.`, original, feedback)
}

// ---------------------------------------------------------------------------
// Content-type guidelines
// ---------------------------------------------------------------------------

const blogGuidelines = `## Content Type: Blog Post

Guidelines:
- Use a clear heading structure (H1 title, H2 sections, H3 subsections).
- Open with a hook that captures attention in the first two sentences.
- Include a meta description (≤160 characters) at the top as a comment.
- Use short paragraphs (2-4 sentences) for readability.
- End with a clear conclusion and call-to-action.
- Optimise for SEO: use keywords naturally in headings and body.

`

const emailGuidelines = `## Content Type: Email

Guidelines:
- Start the response with a subject line on the first line prefixed with "Subject: ".
- Follow with a preview text line prefixed with "Preview: " (≤90 characters).
- Then write the email body.
- Keep paragraphs short (1-3 sentences).
- Include a single, clear call-to-action.
- Use a conversational but purposeful tone.
- Write 3 alternative subject line variants at the end under "## Subject Line Variants".

`

func socialGuidelines(platform string) string {
	var limit string
	switch strings.ToLower(platform) {
	case "twitter", "x":
		limit = "Keep the post under 280 characters."
	case "linkedin":
		limit = "Keep the post under 3000 characters. Use line breaks for readability."
	case "instagram":
		limit = "Keep the caption under 2200 characters. Suggest relevant hashtags."
	case "facebook":
		limit = "Keep the post under 500 characters for best engagement."
	default:
		limit = "Keep the post concise and platform-appropriate."
	}

	return fmt.Sprintf(`## Content Type: Social Media Post

Platform: %s
%s

Guidelines:
- Write punchy, scroll-stopping opening lines.
- Use active voice.
- Include a call-to-action where appropriate.
- Suggest hashtags if the platform supports them.
- Provide 3 variant posts with different angles.

`, strings.ToUpper(platform), limit)
}

const headlineGuidelines = `## Content Type: Headlines

Guidelines:
- Generate 5-10 headline options.
- Mix styles: question, how-to, number-list, bold statement, curiosity gap.
- Keep headlines under 70 characters for SEO.
- Front-load keywords.
- Each headline on its own line, numbered.

`

const adGuidelines = `## Content Type: Ad Copy

Guidelines:
- Write a primary headline (≤30 characters).
- Write a secondary headline (≤30 characters).
- Write description text (≤90 characters).
- Include a clear CTA.
- Provide 3 variant ad sets.
- Focus on benefit-driven language.

`

const landingGuidelines = `## Content Type: Landing Page

Guidelines:
- Start with a hero headline and sub-headline.
- Write 3-5 benefit-focused sections with headings.
- Include social proof placeholder text.
- End with a strong CTA section.
- Use persuasive, benefit-driven language.
- Optimise headings for SEO.

`

const newsletterGuidelines = `## Content Type: Newsletter

Guidelines:
- Start with a subject line prefixed with "Subject: ".
- Include a preview text prefixed with "Preview: ".
- Write a brief intro/greeting.
- Organise content into 2-4 clearly headed sections.
- End with a CTA and sign-off.
- Keep overall length scannable (300-600 words).

`

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func writeConstraints(b *strings.Builder, c Constraints) {
	any := false
	if c.MaxWords > 0 || c.MinWords > 0 || len(c.Keywords) > 0 || c.CTAText != "" {
		b.WriteString("## Constraints\n")
		any = true
	}
	if c.MinWords > 0 {
		fmt.Fprintf(b, "- Minimum word count: %d\n", c.MinWords)
	}
	if c.MaxWords > 0 {
		fmt.Fprintf(b, "- Maximum word count: %d\n", c.MaxWords)
	}
	if len(c.Keywords) > 0 {
		fmt.Fprintf(b, "- Must include these SEO keywords naturally: %s\n", strings.Join(c.Keywords, ", "))
	}
	if c.CTAText != "" {
		fmt.Fprintf(b, "- Call-to-action text: %q\n", c.CTAText)
	}
	if any {
		b.WriteString("\n")
	}
}

func variantInstructions(ct ContentType) string {
	switch ct {
	case TypeSocial:
		return `## Variants
After the main post, provide 3 alternative variants under "## Variants".
Label each variant (e.g. "### Variant 1: shorter", "### Variant 2: with emoji", "### Variant 3: question hook").

`
	case TypeEmail:
		return "" // email already asks for subject variants
	case TypeHeadline:
		return "" // headlines are inherently multi-variant
	case TypeAd:
		return "" // ad guidelines already ask for variants
	default:
		return ""
	}
}

func outputFormatInstructions(format string) string {
	switch strings.ToLower(format) {
	case "html":
		return "## Output Format\nReturn the content as clean HTML. Do not wrap in ```html fences.\n\n"
	case "plain":
		return "## Output Format\nReturn the content as plain text with no markdown formatting.\n\n"
	default:
		return "## Output Format\nReturn the content in Markdown format.\n\n"
	}
}
