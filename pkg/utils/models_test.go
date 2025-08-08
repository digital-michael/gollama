package utils

import (
	"strings"
	"testing"

	"gollma/internal/models"
)

func TestFormatModelList(t *testing.T) {
	tests := []struct {
		name     string
		models   []models.ModelSize
		expected []string // Expected substrings in the output
	}{
		{
			name:   "empty models",
			models: []models.ModelSize{},
			expected: []string{
				"No models found.",
			},
		},
		{
			name: "single model",
			models: []models.ModelSize{
				{Name: "llama2", Size: 7.0},
			},
			expected: []string{
				"Available Models:",
				"llama2",
				"7.0b (default)",
				"Usage Examples:",
				"gollma -m llama2",
			},
		},
		{
			name: "multiple models",
			models: []models.ModelSize{
				{Name: "tiny-model", Size: 0.5},
				{Name: "medium-model", Size: 7.0},
				{Name: "large-model", Size: 13.0},
			},
			expected: []string{
				"Available Models:",
				"tiny-model",
				"0.5b (default)",
				"medium-model",
				"7.0b",
				"large-model",
				"13.0b",
				"Usage Examples:",
				"gollma -m tiny-model",
				"gollma -m medium-model",
			},
		},
		{
			name: "unknown size models",
			models: []models.ModelSize{
				{Name: "custom-model", Size: 1000.0},
			},
			expected: []string{
				"Available Models:",
				"custom-model",
				"Unknown (default)",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatModelList(tt.models)
			
			// Check that all expected substrings are present
			for _, expected := range tt.expected {
				if !strings.Contains(result, expected) {
					t.Errorf("FormatModelList() output missing expected substring %q\nOutput: %s", expected, result)
				}
			}
			
			// Check that the output is not empty (except for empty models case)
			if len(tt.models) > 0 && len(strings.TrimSpace(result)) == 0 {
				t.Errorf("FormatModelList() returned empty output for non-empty models")
			}
		})
	}
}
