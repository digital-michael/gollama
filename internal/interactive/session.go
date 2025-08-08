package interactive

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"gollma/internal/client"
	"gollma/internal/config"
	"gollma/pkg/utils"
)

// Session manages an interactive conversation with the Ollama API
type Session struct {
	client         *client.OllamaClient
	config         *config.Config
	context        strings.Builder
	contextSummary string
	promptCount    int
}

// NewSession creates a new interactive session
func NewSession(client *client.OllamaClient, config *config.Config) *Session {
	return &Session{
		client:      client,
		config:      config,
		promptCount: 0,
	}
}

// Run starts the interactive session
func (s *Session) Run() error {
	// Use specified model or get smallest available
	modelName := s.config.Model
	if modelName == "" {
		var err error
		modelName, err = s.client.GetSmallestModel()
		if err != nil {
			return fmt.Errorf("failed to get smallest model: %v", err)
		}
	}
	if s.config.Verbose {
		fmt.Println("Using model:", modelName)
	}
	fmt.Println("Interactive mode. Type /quit or /bye to exit.")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\n\n/help for commands, or type your prompt\n")
		fmt.Print(":> ")
		if !scanner.Scan() {
			fmt.Println("\nExiting.")
			break
		}
		input := strings.TrimSpace(scanner.Text())
		fmt.Println()

		if err := s.handleInput(input, modelName); err != nil {
			log.Printf("Error handling input: %v", err)
			continue
		}
	}

	return nil
}

// handleInput processes user input and executes appropriate actions
func (s *Session) handleInput(input, modelName string) error {
	switch input {
	case "/quit", "/bye":
		fmt.Println("Goodbye!")
		return fmt.Errorf("session ended")
	case "/help":
		s.showHelp()
		return nil
	case "/status":
		s.showStatus()
		return nil
	}

	// Build prompt with context
	prompt := s.context.String() + input

	// Send request and get response
	response, err := s.client.SendRequest(modelName, prompt)
	if err != nil {
		return fmt.Errorf("failed to send request: %v", err)
	}

	// Clean and print response
	cleaned := utils.CleanResponse(response)
	fmt.Println(cleaned)

	// Append user input and response to context for next prompt
	s.context.WriteString("User: " + input + "\n")
	s.context.WriteString("Assistant: " + cleaned + "\n")
	s.promptCount++

	// Set context summary after first prompt
	if s.promptCount == 1 {
		if len(input) > 64 {
			s.contextSummary = input[:64] + "..."
		} else {
			s.contextSummary = input
		}
	}

	return nil
}

// showHelp displays available commands
func (s *Session) showHelp() {
	fmt.Println("Supported commands in interactive mode:")
	fmt.Println("  /quit or /bye   - Exit interactive mode")
	fmt.Println("  /status         - Show context size, prompt count, and context summary")
	fmt.Println("  /help           - Show this help message")
}

// showStatus displays current session status
func (s *Session) showStatus() {
	fmt.Printf("Context size: %d bytes, Prompts sent: %d\n", s.context.Len(), s.promptCount)
	if s.contextSummary != "" {
		fmt.Printf("Context summary: %s\n", s.contextSummary)
	} else {
		fmt.Println("Context summary: (not available yet)")
	}
}
