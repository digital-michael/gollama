package utils

import (
	"regexp"
	"strings"
)

// CleanResponse removes think tags and cleans the response
func CleanResponse(response string) string {
	// Remove everything between <think>...</think>, including the tags
	re := regexp.MustCompile(`(?s)<think>.*?</think>`)
	cleaned := re.ReplaceAllString(response, "")
	return strings.TrimSpace(cleaned)
}
