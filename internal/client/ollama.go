package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gollma/internal/models"
)

// OllamaClient handles communication with the Ollama API
type OllamaClient struct {
	baseURL string
	verbose bool
}

// NewOllamaClient creates a new Ollama client
func NewOllamaClient(generateURL string, verbose bool) *OllamaClient {
	baseURL := strings.TrimSuffix(generateURL, "/api/generate")
	return &OllamaClient{
		baseURL: baseURL,
		verbose: verbose,
	}
}

// SendRequest handles the HTTP request to Ollama API
func (c *OllamaClient) SendRequest(model, prompt string) (string, error) {
	// Create the request payload
	payload := map[string]interface{}{
		"model":  model,
		"prompt": prompt,
		"stream": false,
	}

	// Marshal the payload into JSON
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("error marshalling payload: %v", err)
	}

	if c.verbose {
		fmt.Println("Request payload:", string(data))
	}

	// Send the POST request
	url := c.baseURL + "/api/generate"
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return "", fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	// Read and return the response
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %v", err)
	}

	if c.verbose {
		fmt.Println("Raw response:", string(body))
	}

	var ollamaResp models.OllamaResponse
	if err := json.Unmarshal(body, &ollamaResp); err != nil {
		return "", fmt.Errorf("error decoding JSON: %v", err)
	}

	return ollamaResp.Response, nil
}

// GetModels returns all available models with their details
func (c *OllamaClient) GetModels() ([]models.ModelSize, error) {
	url := c.baseURL + "/api/tags"
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error fetching models: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading model list: %v", err)
	}
	if c.verbose {
		fmt.Println("Model list response:", string(body))
	}

	var modelsResp models.ModelTagsResponse
	if err := json.Unmarshal(body, &modelsResp); err != nil {
		return nil, fmt.Errorf("error decoding model list JSON: %v", err)
	}

	// Map of model name to size in billions of parameters (estimated)
	modelSizes := map[string]float64{}

	// Regex to extract size pattern like 0.5b, 1b, etc.
	re := regexp.MustCompile(`(?i)(\d+(\.\d+)?)[bB]`)

	for _, model := range modelsResp.Models {
		size := 1000.0 // Default to large if unknown
		if match := re.FindStringSubmatch(model.Name); match != nil {
			size, _ = strconv.ParseFloat(match[1], 64)
		}
		modelSizes[model.Name] = size
	}

	// Convert to slice and sort by size
	var all []models.ModelSize
	for name, sz := range modelSizes {
		all = append(all, models.ModelSize{Name: name, Size: sz})
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].Size < all[j].Size
	})

	return all, nil
}

// GetSmallestModel returns the name of the smallest available model
func (c *OllamaClient) GetSmallestModel() (string, error) {
	models, err := c.GetModels()
	if err != nil {
		return "", err
	}

	if len(models) == 0 {
		return "", fmt.Errorf("no models found")
	}

	if c.verbose {
		fmt.Println("Available models and sizes:")
		for _, m := range models {
			fmt.Printf("  %s: %.2fb\n", m.Name, m.Size)
		}
	}

	return models[0].Name, nil
}
