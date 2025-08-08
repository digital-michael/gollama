# Gollma - Go Ollama Client

A simple command-line client for Ollama written in Go.

## Features

- Simple prompt-based interactions with Ollama models
- Interactive mode for multi-turn conversations
- Automatic model selection (smallest available)
- Configurable API endpoint
- Verbose output for debugging

## Installation

### Using Make (Recommended)

```bash
# Initialize the project
make init

# Build the application
make build

# Install to current directory
make install
```

### Manual Build

```bash
go build -o gollma ./cmd/gollma
```

## Usage

### Basic Usage

```bash
# Simple prompt
./gollma "What is the capital of France?"

# With verbose output
./gollma -v "Explain quantum computing"

# Specify a model
./gollma -m llama2 "Write a haiku about programming"
```

### Interactive Mode

```bash
# Start interactive session
./gollma -i

# Interactive mode with verbose output
./gollma -i -v
```

### Command-Line Options

| Flag | Long Flag | Description | Default |
|------|-----------|-------------|---------|
| `-v` | `--verbose` | Enable verbose output | false |
| `-i` | `--interactive` | Run in interactive mode | false |
| `-m` | `--model` | Specify model to use | smallest available |
| `-u` | `--url` | Ollama API endpoint | `http://localhost:11434/api/generate` |
| `-l` | `--list-models` | List available models and exit | false |

### Interactive Mode Commands

When running in interactive mode, you can use these commands:

- `/help` - Show available commands
- `/status` - Show context size and prompt count
- `/quit` or `/bye` - Exit interactive mode

## Examples

```bash
# Basic question
./gollma "What makes brown color?"

# Interactive session
./gollma -i

# List available models
./gollma -l

# Verbose output with specific model
./gollma -v -m llama2 "What is the capital of France?"

# Custom API endpoint
./gollma -u "http://192.168.1.100:11434/api/generate" "Hello world"
```

## Requirements

- Go 1.16 or later
- Ollama server running locally (or accessible via network)

## Project Structure

```
gollma/
├── cmd/
│   └── gollma/
│       └── main.go          # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration and flag parsing
│   ├── client/
│   │   └── ollama.go        # Ollama API client
│   ├── models/
│   │   └── types.go         # Data models and types
│   └── interactive/
│       └── session.go       # Interactive session management
├── pkg/
│   └── utils/
│       └── response.go      # Response processing utilities
├── go.mod                   # Go module definition
├── Makefile                 # Build and development tasks
└── README.md               # This file
```

## Architecture

The application follows good separation of concerns:

- **Configuration** (`internal/config/`): Uses Go's standard `flag` package for command-line parsing
- **HTTP Client** (`internal/client/`): Centralized Ollama API communication
- **Data Models** (`internal/models/`): Type definitions for API responses
- **Response Processing** (`pkg/utils/`): Output formatting and cleaning utilities
- **Interactive Mode** (`internal/interactive/`): Multi-turn conversation management
- **Application Entry** (`cmd/gollma/`): Main orchestration and flow control

## Development

### Available Make Commands

```bash
make init              # Initialize the project (go mod tidy)
make clean             # Remove build artifacts
make build             # Build the application
make install           # Build and install to current directory
make run PROMPT="..."  # Run with a prompt
make run-interactive   # Run in interactive mode
make run-verbose       # Run with verbose output
make list-models       # List available models
make test              # Run tests
make fmt               # Format code
make lint              # Lint code
make help              # Show all available commands
```

### Examples

```bash
# Run with a prompt
make run PROMPT="What is the capital of France?"

# Run in interactive mode
make run-interactive

# List available models
make list-models

# Run with verbose output
make run-verbose PROMPT="Explain quantum computing"
```

## Error Handling

The application includes comprehensive error handling for:
- Network connectivity issues
- JSON parsing errors
- Invalid model specifications
- Missing prompts
