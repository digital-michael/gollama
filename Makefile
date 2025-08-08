# Gollma Makefile
# Provides common development tasks

# Variables
BINARY_NAME=gollma
BUILD_DIR=build
MAIN_PATH=cmd/gollma

# Default target
.PHONY: all
all: clean build

# Initialize the project
.PHONY: init
init:
	@echo "Initializing Gollma project..."
	go mod tidy
	go mod download
	@echo "Project initialized successfully!"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	rm -f $(BINARY_NAME)
	rm -f gollma
	rm -f quick
	rm -f quick2
	@echo "Clean complete!"

# Build the application
.PHONY: build
build:
	@echo "Building Gollma..."
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./$(MAIN_PATH)
	@echo "Build complete! Binary: $(BUILD_DIR)/$(BINARY_NAME)"

# Build and install to current directory
.PHONY: install
install: build
	@echo "Installing Gollma..."
	cp $(BUILD_DIR)/$(BINARY_NAME) ./$(BINARY_NAME)
	@echo "Install complete! Binary: ./$(BINARY_NAME)"

# Run the application (requires prompt argument)
.PHONY: run
run: build
	@echo "Running Gollma..."
	@if [ -z "$(PROMPT)" ]; then \
		echo "Error: PROMPT variable is required"; \
		echo "Usage: make run PROMPT=\"Your question here\""; \
		exit 1; \
	fi
	$(BUILD_DIR)/$(BINARY_NAME) "$(PROMPT)"

# Run in interactive mode
.PHONY: run-interactive
run-interactive: build
	@echo "Running Gollma in interactive mode..."
	$(BUILD_DIR)/$(BINARY_NAME) -i

# Run with verbose output
.PHONY: run-verbose
run-verbose: build
	@echo "Running Gollma with verbose output..."
	@if [ -z "$(PROMPT)" ]; then \
		echo "Error: PROMPT variable is required"; \
		echo "Usage: make run-verbose PROMPT=\"Your question here\""; \
		exit 1; \
	fi
	$(BUILD_DIR)/$(BINARY_NAME) -v "$(PROMPT)"

# List available models
.PHONY: list-models
list-models: build
	@echo "Listing available models..."
	$(BUILD_DIR)/$(BINARY_NAME) -l

# Test the application
.PHONY: test
test:
	@echo "Running tests..."
	go test ./...
	@echo "Tests complete!"

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "Formatting complete!"

# Lint code
.PHONY: lint
lint:
	@echo "Linting code..."
	golangci-lint run
	@echo "Linting complete!"

# Show help
.PHONY: help
help:
	@echo "Gollma Makefile Commands:"
	@echo "  init              - Initialize the project (go mod tidy)"
	@echo "  clean             - Remove build artifacts"
	@echo "  build             - Build the application"
	@echo "  install           - Build and install to current directory"
	@echo "  run PROMPT=\"...\"  - Run with a prompt"
	@echo "  run-interactive   - Run in interactive mode"
	@echo "  run-verbose       - Run with verbose output"
	@echo "  list-models       - List available models"
	@echo "  test              - Run tests"
	@echo "  fmt               - Format code"
	@echo "  lint              - Lint code"
	@echo "  help              - Show this help"
	@echo ""
	@echo "Examples:"
	@echo "  make run PROMPT=\"What is the capital of France?\""
	@echo "  make run-interactive"
	@echo "  make run-verbose PROMPT=\"Explain quantum computing\""
	@echo "  make list-models"
