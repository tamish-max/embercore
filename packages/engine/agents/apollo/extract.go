package apollo

import (
	"math"
	"strings"
	"unicode"
)

// extractContent strips optional markdown code fences from an LLM response
// and returns the inner content.
func extractContent(raw string) string {
	trimmed := strings.TrimSpace(raw)

	// Strip wrapping ```markdown ... ``` or ``` ... ```
	for _, prefix := range []string{"```markdown\n", "```md\n", "```html\n", "```\n"} {
		if strings.HasPrefix(trimmed, prefix) {
			trimmed = trimmed[len(prefix):]
			if idx := strings.LastIndex(trimmed, "```"); idx >= 0 {
				trimmed = trimmed[:idx]
			}
			return strings.TrimSpace(trimmed)
		}
	}
	return trimmed
}

// countWords returns the number of whitespace-delimited words in text.
func countWords(text string) int {
	return len(strings.Fields(text))
}

// calculateSEOScore returns a score from 0-100 based on keyword density.
// The score is: (unique keywords found / total keywords) * 100, capped at 100.
func calculateSEOScore(content string, keywords []string) int {
	if len(keywords) == 0 {
		return 0
	}

	lower := strings.ToLower(content)
	found := 0
	for _, kw := range keywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			found++
		}
	}

	score := int(math.Round(float64(found) / float64(len(keywords)) * 100))
	if score > 100 {
		score = 100
	}
	return score
}

// estimateReadingLevel returns "easy", "moderate", or "advanced" based on
// average words per sentence.
//   - < 15 words/sentence → "easy"
//   - 15-25 words/sentence → "moderate"
//   - > 25 words/sentence → "advanced"
func estimateReadingLevel(text string) string {
	sentences := splitSentences(text)
	if len(sentences) == 0 {
		return "easy"
	}

	totalWords := 0
	for _, s := range sentences {
		totalWords += len(strings.Fields(s))
	}

	avg := float64(totalWords) / float64(len(sentences))
	switch {
	case avg < 15:
		return "easy"
	case avg <= 25:
		return "moderate"
	default:
		return "advanced"
	}
}

// splitSentences splits text into sentences by punctuation (.!?).
// Headings and blank lines are ignored.
func splitSentences(text string) []string {
	var sentences []string
	var current strings.Builder

	for _, r := range text {
		current.WriteRune(r)
		if r == '.' || r == '!' || r == '?' {
			s := strings.TrimSpace(current.String())
			if wordCount := len(strings.Fields(s)); wordCount > 0 {
				sentences = append(sentences, s)
			}
			current.Reset()
		}
	}

	// Remaining text without terminal punctuation.
	if s := strings.TrimSpace(current.String()); len(strings.Fields(s)) > 2 {
		sentences = append(sentences, s)
	}
	return sentences
}

// extractEmailSubject tries to extract a "Subject: ..." line from content.
func extractEmailSubject(content string) string {
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		lower := strings.ToLower(t)
		if strings.HasPrefix(lower, "subject:") {
			return strings.TrimSpace(t[len("subject:"):])
		}
		// Also handle bold markdown: **Subject:** ...
		clean := stripMarkdownBold(lower)
		if strings.HasPrefix(clean, "subject:") {
			return strings.TrimSpace(stripMarkdownBold(t)[len("subject:"):])
		}
	}
	return ""
}

// extractVariants parses "## Variants" or "### Variant N: label" sections.
func extractVariants(content string) []Variant {
	var variants []Variant
	lines := strings.Split(content, "\n")

	inVariant := false
	var label string
	var buf strings.Builder

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Detect variant header.
		if isVariantHeader(trimmed) {
			// Flush previous variant.
			if inVariant && buf.Len() > 0 {
				variants = append(variants, Variant{
					Label:   label,
					Content: strings.TrimSpace(buf.String()),
				})
				buf.Reset()
			}
			label = extractVariantLabel(trimmed)
			inVariant = true
			continue
		}

		if inVariant {
			buf.WriteString(line)
			buf.WriteString("\n")
		}
	}

	// Flush last variant.
	if inVariant && buf.Len() > 0 {
		variants = append(variants, Variant{
			Label:   label,
			Content: strings.TrimSpace(buf.String()),
		})
	}

	return variants
}

func isVariantHeader(line string) bool {
	lower := strings.ToLower(line)
	// Match "### Variant 1: ..." but not the section header "## Variants"
	if strings.HasPrefix(lower, "### variant") {
		return true
	}
	// Match "## Variant 1:" (numbered) but not "## Variants" (section header)
	if strings.HasPrefix(lower, "## variant") {
		rest := strings.TrimSpace(lower[len("## variant"):])
		// If it starts with "s" it's the "## Variants" section header
		if strings.HasPrefix(rest, "s") || rest == "" {
			return false
		}
		return true
	}
	return false
}

func extractVariantLabel(header string) string {
	// "### Variant 1: shorter" → "shorter"
	if idx := strings.Index(header, ":"); idx >= 0 {
		return strings.TrimSpace(header[idx+1:])
	}
	// fallback: use everything after "Variant"
	lower := strings.ToLower(header)
	if idx := strings.Index(lower, "variant"); idx >= 0 {
		return strings.TrimSpace(header[idx+len("variant"):])
	}
	return header
}

func stripMarkdownBold(s string) string {
	return strings.ReplaceAll(s, "**", "")
}

// stripNonContent removes markdown headings, links, and formatting for
// cleaner word counting and analysis.
func stripNonContent(s string) string {
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if trimmed == "---" || trimmed == "***" {
			continue
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	result := b.String()
	// Strip inline markdown.
	for _, ch := range []string{"**", "__", "*", "_", "`"} {
		result = strings.ReplaceAll(result, ch, "")
	}
	// Strip links [text](url) → text
	result = stripLinks(result)
	return result
}

func stripLinks(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '[' {
			end := strings.Index(s[i:], "](")
			if end > 0 {
				text := s[i+1 : i+end]
				closeP := strings.Index(s[i+end:], ")")
				if closeP > 0 {
					b.WriteString(text)
					i += end + closeP + 1
					continue
				}
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// isLetter reports if r is a letter (used internally).
var _ = unicode.IsLetter
