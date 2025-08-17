TARGET := comicpacker
BUILD_DIR := bin
SOURCE := ./cmd/comicpacker.go

.PHONY: all
all: windows linux

.PHONY: windows
windows:
	@echo "Building Windows executable..."
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(TARGET)-windows.exe $(SOURCE)

.PHONY: linux
linux:
	@echo "Building Linux executable..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(TARGET)-linux $(SOURCE)

.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)/*

.PHONY: help
help:
	@echo "Usage:"
	@echo "  make all     # Build for both Windows and Linux (default)"
	@echo "  make windows # Build only for Windows"
	@echo "  make linux   # Build only for Linux"
	@echo "  make clean   # Clean build artifacts"
	@echo "  make help    # Show this help message"

.DEFAULT_GOAL := all