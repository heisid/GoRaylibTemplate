APP_NAME := sim
SRC := ./...
BUILD_DIR := build

# Default Go build flags
GO_FLAGS := -v

# Debug build flags
DEBUG_FLAGS := -gcflags "all=-N -l"

.PHONY: all run linux windows clean debug

all: run

## Run natively
run:
	@echo ">> Running $(APP_NAME)..."
	go run $(SRC)

## Build for Linux
linux:
	@echo ">> Building for Linux..."
	GOOS=linux GOARCH=amd64 go build $(GO_FLAGS) -o $(BUILD_DIR)/$(APP_NAME) main.go

## Build for Windows
windows:
	@echo ">> Building for Windows..."
	GOOS=windows GOARCH=amd64 go build $(GO_FLAGS) -o $(BUILD_DIR)/$(APP_NAME).exe main.go

## Debug (using Delve)
debug:
	@echo ">> Running debug mode..."
	dlv debug --headless --listen=:2345 --api-version=2

## Clean build artifacts
clean:
	@echo ">> Cleaning..."
	rm -rf $(BUILD_DIR)/
