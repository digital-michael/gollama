package models

// OllamaResponse represents the structure to decode Ollama's JSON response
type OllamaResponse struct {
	Response string `json:"response"`
}

// ModelTagsResponse represents the structure for tags response
type ModelTagsResponse struct {
	Models []Model `json:"models"`
}

// Model represents a single model in the tags response
type Model struct {
	Name string  `json:"name"`
	Size float64 `json:"size"` // Size is optional; fallback to parsing name
}

// ModelSize represents a model with its size for sorting
type ModelSize struct {
	Name string
	Size float64
}
