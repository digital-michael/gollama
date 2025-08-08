package utils

import (
	"fmt"
	"sort"
	"strings"

	"gollma/internal/models"
)

// FormatModelList formats the list of models for display
func FormatModelList(models []models.ModelSize) string {
	if len(models) == 0 {
		return "No models found."
	}

	var sb strings.Builder
	
	// Header
	sb.WriteString("Available Models:\n")
	sb.WriteString("================\n\n")
	
	// Find the longest model name for alignment
	maxNameLen := 0
	for _, model := range models {
		if len(model.Name) > maxNameLen {
			maxNameLen = len(model.Name)
		}
	}

	// Sort by size (smallest first)
	sort.Slice(models, func(i, j int) bool {
		return models[i].Size < models[j].Size
	})

	// Display models with size information
	for i, model := range models {
		// Format size
		var sizeStr string
		if model.Size >= 1000 {
			sizeStr = "Unknown"
		} else {
			sizeStr = fmt.Sprintf("%.1fb", model.Size)
		}

		// Add indicator for smallest model
		indicator := ""
		if i == 0 {
			indicator = " (default)"
		}

		// Format the line with proper alignment
		line := fmt.Sprintf("%-*s %8s%s\n", maxNameLen, model.Name, sizeStr, indicator)
		sb.WriteString(line)
	}

	// Footer with usage examples
	sb.WriteString("\nUsage Examples:\n")
	sb.WriteString("===============\n")
	sb.WriteString(fmt.Sprintf("  gollma -m %s \"Your prompt here\"\n", models[0].Name))
	if len(models) > 1 {
		sb.WriteString(fmt.Sprintf("  gollma -m %s \"Your prompt here\"\n", models[1].Name))
	}
	sb.WriteString("  gollma -i                    # Interactive mode with default model\n")
	sb.WriteString("  gollma -v -m <model> \"...\"  # Verbose output with specific model\n")

	return sb.String()
}
