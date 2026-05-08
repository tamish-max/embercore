package hephaestus

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
)

// assembleEmailHTML builds a responsive HTML email from content pieces.
func assembleEmailHTML(req BuildRequest) string {
	brand := req.Config.Brand
	primaryColor := brand.PrimaryColor
	if primaryColor == "" {
		primaryColor = "#333333"
	}
	secondaryColor := brand.SecondaryColor
	if secondaryColor == "" {
		secondaryColor = "#007bff"
	}
	fontFamily := brand.FontFamily
	if fontFamily == "" {
		fontFamily = "Arial, Helvetica, sans-serif"
	}

	headline := html.EscapeString(req.Content["headline"])
	body := req.Content["body"]
	subject := html.EscapeString(req.Content["subject"])
	if subject == "" {
		subject = headline
	}
	ctaText := html.EscapeString(req.Content["cta_text"])
	ctaURL := html.EscapeString(req.Content["cta_url"])
	if ctaURL == "" {
		ctaURL = "#"
	}

	// Build asset images
	var imageHTML string
	for _, a := range req.Assets {
		if a.Type == "image" {
			alt := a.AltText
			if alt == "" {
				alt = a.Name
			}
			imageHTML += fmt.Sprintf(`<img src="%s" alt="%s" style="max-width:100%%;height:auto;display:block;margin:16px 0;">`, html.EscapeString(a.URL), html.EscapeString(alt))
		}
	}

	var b strings.Builder
	b.WriteString(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>`)
	b.WriteString(subject)
	b.WriteString(`</title>
<style>
  body { margin: 0; padding: 0; background-color: #f4f4f4; font-family: `)
	b.WriteString(fontFamily)
	b.WriteString(`; }
  .wrapper { width: 100%; background-color: #f4f4f4; padding: 20px 0; }
  .container { max-width: 600px; margin: 0 auto; background-color: #ffffff; border-radius: 8px; overflow: hidden; }
  .header { background-color: `)
	b.WriteString(primaryColor)
	b.WriteString(`; padding: 24px; text-align: center; }
  .header h1 { color: #ffffff; margin: 0; font-size: 24px; }
  .body { padding: 32px 24px; color: #333333; line-height: 1.6; font-size: 16px; }
  .cta { text-align: center; padding: 16px 24px 32px; }
  .cta a { display: inline-block; background-color: `)
	b.WriteString(secondaryColor)
	b.WriteString(`; color: #ffffff; text-decoration: none; padding: 14px 32px; border-radius: 6px; font-size: 16px; font-weight: bold; }
  .footer { background-color: #f8f8f8; padding: 16px 24px; text-align: center; font-size: 12px; color: #999999; }
  @media only screen and (max-width: 620px) {
    .container { width: 100% !important; border-radius: 0 !important; }
    .body { padding: 24px 16px !important; }
    .cta a { display: block !important; padding: 16px !important; }
  }
</style>
</head>
<body>
<div class="wrapper">
  <div class="container">
    <div class="header">`)
	if brand.LogoURL != "" {
		b.WriteString(fmt.Sprintf(`
      <img src="%s" alt="%s" style="max-width:150px;height:auto;">`, html.EscapeString(brand.LogoURL), html.EscapeString(brand.CompanyName)))
	} else {
		headerText := html.EscapeString(brand.CompanyName)
		if headerText == "" {
			headerText = subject
		}
		b.WriteString(fmt.Sprintf(`
      <h1>%s</h1>`, headerText))
	}
	b.WriteString(`
    </div>
    <div class="body">`)
	if headline != "" {
		b.WriteString(fmt.Sprintf(`
      <h2 style="margin-top:0;">%s</h2>`, headline))
	}
	b.WriteString("\n      ")
	b.WriteString(body)
	if imageHTML != "" {
		b.WriteString("\n      ")
		b.WriteString(imageHTML)
	}
	b.WriteString(`
    </div>`)
	if ctaText != "" {
		b.WriteString(fmt.Sprintf(`
    <div class="cta">
      <a href="%s">%s</a>
    </div>`, ctaURL, ctaText))
	}
	b.WriteString(`
    <div class="footer">
      `)
	if brand.FooterText != "" {
		b.WriteString(html.EscapeString(brand.FooterText))
	} else if brand.CompanyName != "" {
		b.WriteString(fmt.Sprintf("&copy; %s. All rights reserved.", html.EscapeString(brand.CompanyName)))
	}
	b.WriteString(`
    </div>
  </div>
</div>
</body>
</html>`)

	return b.String()
}

// assembleBlogPost builds a markdown blog post with YAML frontmatter.
func assembleBlogPost(req BuildRequest) string {
	var b strings.Builder

	// Frontmatter
	b.WriteString("---\n")
	title := req.Content["title"]
	if title == "" {
		title = req.Content["headline"]
	}
	b.WriteString(fmt.Sprintf("title: %q\n", title))
	if author := req.Content["author"]; author != "" {
		b.WriteString(fmt.Sprintf("author: %q\n", author))
	}
	if date := req.Content["date"]; date != "" {
		b.WriteString(fmt.Sprintf("date: %q\n", date))
	}
	if desc := req.Content["description"]; desc != "" {
		b.WriteString(fmt.Sprintf("description: %q\n", desc))
	}
	if tags := req.Content["tags"]; tags != "" {
		// Quote each tag to prevent YAML injection.
		rawTags := strings.Split(tags, ",")
		var quotedTags []string
		for _, t := range rawTags {
			t = strings.TrimSpace(t)
			if t != "" {
				quotedTags = append(quotedTags, fmt.Sprintf("%q", t))
			}
		}
		b.WriteString(fmt.Sprintf("tags: [%s]\n", strings.Join(quotedTags, ", ")))
	}
	b.WriteString("---\n\n")

	// Title
	b.WriteString(fmt.Sprintf("# %s\n\n", title))

	// Subtitle
	if subtitle := req.Content["subtitle"]; subtitle != "" {
		b.WriteString(fmt.Sprintf("*%s*\n\n", subtitle))
	}

	// Body
	b.WriteString(req.Content["body"])
	b.WriteString("\n")

	// Author bio
	if bio := req.Content["author_bio"]; bio != "" {
		b.WriteString("\n---\n\n**About the Author**\n\n")
		b.WriteString(bio)
		b.WriteString("\n")
	}

	return b.String()
}

// socialPost represents a single platform-specific post.
type socialPost struct {
	Platform  string   `json:"platform"`
	Text      string   `json:"text"`
	CharCount int      `json:"char_count,omitempty"`
	Hashtags  []string `json:"hashtags,omitempty"`
}

// assembleSocialPack builds a JSON package of platform-specific posts.
func assembleSocialPack(req BuildRequest) string {
	posts := make([]socialPost, 0)

	// Twitter/X post
	if text := req.Content["twitter"]; text != "" {
		posts = append(posts, socialPost{
			Platform:  "twitter",
			Text:      text,
			CharCount: len(text),
		})
	}

	// LinkedIn post
	if text := req.Content["linkedin"]; text != "" {
		hashtags := extractHashtags(text)
		posts = append(posts, socialPost{
			Platform: "linkedin",
			Text:     text,
			Hashtags: hashtags,
		})
	}

	// Facebook post
	if text := req.Content["facebook"]; text != "" {
		posts = append(posts, socialPost{
			Platform:  "facebook",
			Text:      text,
			CharCount: len(text),
		})
	}

	// Instagram post
	if text := req.Content["instagram"]; text != "" {
		hashtags := extractHashtags(text)
		posts = append(posts, socialPost{
			Platform: "instagram",
			Text:     text,
			Hashtags: hashtags,
		})
	}

	// If no platform-specific keys, use generic "text" for all platforms
	if len(posts) == 0 {
		text := req.Content["text"]
		if text == "" {
			text = req.Content["body"]
		}
		if text != "" {
			hashtags := extractHashtags(text)
			posts = append(posts,
				socialPost{Platform: "twitter", Text: text, CharCount: len(text)},
				socialPost{Platform: "linkedin", Text: text, Hashtags: hashtags},
			)
		}
	}

	result := map[string]interface{}{
		"posts": posts,
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": "marshal failed: %s"}`, err.Error())
	}
	return string(data)
}

// extractHashtags pulls hashtag strings from text.
func extractHashtags(text string) []string {
	re := regexp.MustCompile(`#(\w+)`)
	matches := re.FindAllStringSubmatch(text, -1)
	tags := make([]string, 0, len(matches))
	for _, m := range matches {
		tags = append(tags, m[1])
	}
	return tags
}

// inlineCSS moves declarations from <style> blocks to inline style attributes.
// It handles common cases: element selectors (h1, p, etc.) and class selectors (.class).
func inlineCSS(html string) string {
	styleRe := regexp.MustCompile(`(?s)<style[^>]*>(.*?)</style>`)
	styleMatch := styleRe.FindStringSubmatch(html)
	if len(styleMatch) < 2 {
		return html
	}

	cssBlock := styleMatch[1]
	rules := parseCSSRules(cssBlock)

	result := html

	for selector, declarations := range rules {
		styleAttr := strings.Join(declarations, " ")
		selector = strings.TrimSpace(selector)

		if strings.HasPrefix(selector, ".") {
			// Class selector
			className := strings.TrimPrefix(selector, ".")
			// Match elements with this class
			classRe := regexp.MustCompile(fmt.Sprintf(`(<\w+)([^>]*class="[^"]*\b%s\b[^"]*"[^>]*)(/?>)`, regexp.QuoteMeta(className)))
			result = classRe.ReplaceAllStringFunc(result, func(match string) string {
				submatches := classRe.FindStringSubmatch(match)
				if len(submatches) < 4 {
					return match
				}
				if strings.Contains(submatches[2], `style="`) {
					return strings.Replace(match, `style="`, fmt.Sprintf(`style="%s `, styleAttr), 1)
				}
				return submatches[1] + fmt.Sprintf(` style="%s"`, styleAttr) + submatches[2] + submatches[3]
			})
		} else if !strings.Contains(selector, " ") && !strings.Contains(selector, ":") && !strings.Contains(selector, "@") && !strings.Contains(selector, ",") {
			// Simple element selector
			tagRe := regexp.MustCompile(fmt.Sprintf(`(<%s)(\s[^>]*)?(>)`, regexp.QuoteMeta(selector)))
			result = tagRe.ReplaceAllStringFunc(result, func(match string) string {
				submatches := tagRe.FindStringSubmatch(match)
				if len(submatches) < 4 {
					return match
				}
				attrs := submatches[2]
				if strings.Contains(attrs, `style="`) {
					return strings.Replace(match, `style="`, fmt.Sprintf(`style="%s `, styleAttr), 1)
				}
				return submatches[1] + fmt.Sprintf(` style="%s"`, styleAttr) + attrs + submatches[3]
			})
		}
	}

	// Remove the style block
	result = styleRe.ReplaceAllString(result, "")

	return result
}

// parseCSSRules extracts selector → declarations from a CSS block.
func parseCSSRules(css string) map[string][]string {
	rules := make(map[string][]string)
	// Match selector { declarations }
	ruleRe := regexp.MustCompile(`(?s)([^{@]+?)\{([^}]*)\}`)
	matches := ruleRe.FindAllStringSubmatch(css, -1)
	for _, m := range matches {
		selector := strings.TrimSpace(m[1])
		decls := strings.TrimSpace(m[2])
		if selector == "" || decls == "" {
			continue
		}
		// Skip media queries and pseudo-selectors for simplicity
		if strings.HasPrefix(selector, "@") || strings.Contains(selector, ":") {
			continue
		}
		// Normalise declarations
		parts := strings.Split(decls, ";")
		var cleaned []string
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				cleaned = append(cleaned, p+";")
			}
		}
		rules[selector] = cleaned
	}
	return rules
}

// minifyHTML strips comments and collapses whitespace between tags.
func minifyHTML(html string) string {
	// Remove HTML comments
	commentRe := regexp.MustCompile(`(?s)<!--.*?-->`)
	result := commentRe.ReplaceAllString(html, "")

	// Collapse whitespace between tags
	betweenTagsRe := regexp.MustCompile(`>\s+<`)
	result = betweenTagsRe.ReplaceAllString(result, "><")

	// Collapse multiple spaces/newlines into single space within text
	wsRe := regexp.MustCompile(`\s{2,}`)
	result = wsRe.ReplaceAllString(result, " ")

	return strings.TrimSpace(result)
}
