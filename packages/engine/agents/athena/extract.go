package athena

import (
	"fmt"
	"strings"
)

// ExtractYAML finds the first ```yaml ... ``` fenced block in text and returns
// its content. Returns an error if no YAML block is found.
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
	return nil, fmt.Errorf("athena: no ```yaml fenced block found in response")
}
