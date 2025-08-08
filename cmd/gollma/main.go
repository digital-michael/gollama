package main

import (
	"fmt"
	"log"
	"strings"

	"gollma/internal/client"
	"gollma/internal/config"
	"gollma/internal/interactive"
	"gollma/pkg/utils"
)

func main() {
	// Parse command-line flags
	cfg := config.ParseFlags()

	// Create Ollama client
	ollamaClient := client.NewOllamaClient(cfg.URL, cfg.Verbose)

	// Handle list models command
	if cfg.ListModels {
		models, err := ollamaClient.GetModels()
		if err != nil {
			log.Fatalf("Failed to get models: %v", err)
		}
		fmt.Print(utils.FormatModelList(models))
		return
	}

	if cfg.Interactive {
		// Run interactive mode
		session := interactive.NewSession(ollamaClient, cfg)
		if err := session.Run(); err != nil && err.Error() != "session ended" {
			log.Fatalf("Interactive session error: %v", err)
		}
		return
	}

	// Get remaining arguments as the prompt
	args := config.GetRemainingArgs()
	if len(args) == 0 {
		log.Fatal("Please provide a prompt.\nExample: go run main.go What makes brown color?\n         ./gollma What makes brown color?")
	}

	userPrompt := strings.Join(args, " ")

	// Use specified model or get smallest available
	modelName := cfg.Model
	if modelName == "" {
		var err error
		modelName, err = ollamaClient.GetSmallestModel()
		if err != nil {
			log.Fatalf("Failed to get smallest model: %v", err)
		}
	}
	if cfg.Verbose {
		fmt.Println("Using model:", modelName)
	}

	// Send request and get response
	response, err := ollamaClient.SendRequest(modelName, userPrompt)
	if err != nil {
		log.Fatalf("Failed to send request: %v", err)
	}

	// Clean and print response
	cleaned := utils.CleanResponse(response)
	fmt.Println(cleaned)
}
