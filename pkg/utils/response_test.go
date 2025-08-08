package utils

import (
	"testing"
)

func TestCleanResponse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "no think tags",
			input:    "This is a normal response",
			expected: "This is a normal response",
		},
		{
			name:     "with think tags",
			input:    "This is a response <think>internal reasoning</think> with think tags",
			expected: "This is a response  with think tags",
		},
		{
			name:     "only think tags",
			input:    "<think>internal reasoning</think>",
			expected: "",
		},
		{
			name:     "multiple think tags",
			input:    "Start <think>first</think> middle <think>second</think> end",
			expected: "Start  middle  end",
		},
		{
			name:     "multiline think tags",
			input:    "Start\n<think>line1\nline2</think>\nEnd",
			expected: "Start\n\nEnd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CleanResponse(tt.input)
			if result != tt.expected {
				t.Errorf("CleanResponse() = %q, want %q", result, tt.expected)
			}
		})
	}
}
