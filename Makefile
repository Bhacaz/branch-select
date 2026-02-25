.PHONY: build install clean test

# Build variables
BINARY_NAME=branch-select
BUILD_DIR=.
GO_FILES=$(shell find . -name '*.go' -type f)

# Build flags for smaller binary
LDFLAGS=-ldflags="-s -w"

# Default target
all: build

# Build the binary
build: $(GO_FILES)
	@echo "Building $(BINARY_NAME)..."
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"
	@ls -lh $(BUILD_DIR)/$(BINARY_NAME)

# Build with upx compression (requires upx to be installed)
build-compressed: build
	@echo "Compressing binary with upx..."
	@if command -v upx > /dev/null; then \
		upx --best --lzma $(BUILD_DIR)/$(BINARY_NAME); \
		echo "Compression complete"; \
		ls -lh $(BUILD_DIR)/$(BINARY_NAME); \
	else \
		echo "upx not found. Install with: brew install upx (macOS) or apt-get install upx (Linux)"; \
		exit 1; \
	fi

# Install to local bin
install: build
	@echo "Installing to ~/.local/bin/..."
	@mkdir -p ~/.local/bin
	@cp $(BUILD_DIR)/$(BINARY_NAME) ~/.local/bin/
	@echo "Installed to ~/.local/bin/$(BINARY_NAME)"
	@echo "Make sure ~/.local/bin is in your PATH"

# Install with compression
install-compressed: build-compressed
	@echo "Installing to ~/.local/bin/..."
	@mkdir -p ~/.local/bin
	@cp $(BUILD_DIR)/$(BINARY_NAME) ~/.local/bin/
	@echo "Installed compressed binary to ~/.local/bin/$(BINARY_NAME)"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(BUILD_DIR)/$(BINARY_NAME)
	@echo "Clean complete"

# Run the application
run: build
	@./$(BUILD_DIR)/$(BINARY_NAME)

# Show help
help:
	@echo "Available targets:"
	@echo "  make build              - Build the binary"
	@echo "  make build-compressed   - Build and compress with upx"
	@echo "  make install            - Build and install to ~/.local/bin"
	@echo "  make install-compressed - Build, compress and install"
	@echo "  make clean              - Remove build artifacts"
	@echo "  make run                - Build and run"
	@echo "  make help               - Show this help message"
