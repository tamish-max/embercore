package athena

import (
	"fmt"
	"strings"
)

// ExtractYAML finds the first ```yaml ... ``` fenced block in text and returns
// its content. If no fenced block is found, it falls back to parsing the entire
// text as raw YAML.
func ExtractYAML(text string) ([]byte, error) {
	// Try ```yaml first, then bare ```
	markers := []string{"```yaml", "```yml"}
	for _, marker := range markers {
		start := strings.Index(text, marker)
		if start == -1 {
			continue
		}
		// Move past the marker and the newline
		contentStart := start + len(marker)
		if contentStart < len(text) && text[contentStart] == '\n' {
			contentStart++
		}
		end := strings.Index(text[contentStart:], "```")
		if end == -1 {
			continue
		}
		content := strings.TrimSpace(text[contentStart : contentStart+end])
		if content == "" {
			continue
		}
		return []byte(content), nil
	}

	// Fallback: try parsing the raw text as YAML.
	trimmed := strings.TrimSpace(text)
	if trimmed != "" && looksLikeYAML(trimmed) {
		return []byte(trimmed), nil
	}

	return nil, fmt.Errorf("athena: no YAML content found in response (no fenced block and raw parse failed)")
}

// looksLikeYAML performs a basic check: the text must contain at least one
// "key: value" line to be treated as raw YAML.
func looksLikeYAML(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, ": ") || strings.HasSuffix(line, ":") {
			return true
		}
	}
	return false
}
