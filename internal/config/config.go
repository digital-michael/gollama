package config

import (
	"flag"
	"fmt"
	"os"
)

// Config holds all application configuration
type Config struct {
	Verbose     bool
	Interactive bool
	Model       string
	URL         string
	ListModels  bool
}

// ParseFlags handles command-line argument parsing using the standard flag package
func ParseFlags() *Config {
	config := &Config{}

	// Define flags
	flag.BoolVar(&config.Verbose, "v", false, "Enable verbose output")
	flag.BoolVar(&config.Verbose, "verbose", false, "Enable verbose output")
	flag.BoolVar(&config.Interactive, "i", false, "Run in interactive mode")
	flag.BoolVar(&config.Interactive, "interactive", false, "Run in interactive mode")
	flag.StringVar(&config.Model, "m", "", "Specify model to use (default: smallest available)")
	flag.StringVar(&config.Model, "model", "", "Specify model to use (default: smallest available)")
	flag.StringVar(&config.URL, "u", "http://localhost:11434/api/generate", "Ollama API endpoint")
	flag.StringVar(&config.URL, "url", "http://localhost:11434/api/generate", "Ollama API endpoint")
	flag.BoolVar(&config.ListModels, "l", false, "List available models and exit")
	flag.BoolVar(&config.ListModels, "list-models", false, "List available models and exit")

	// Custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] <prompt>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s What makes brown color?\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -i\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -v -m llama2 What is the capital of France?\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -l\n", os.Args[0])
	}

	flag.Parse()
	return config
}

// GetRemainingArgs returns the remaining command-line arguments after flags
func GetRemainingArgs() []string {
	return flag.Args()
}
