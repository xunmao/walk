# Makefile for walk project
.DEFAULT_GOAL := all

.PHONY: build fmt vet clean all win deploy docs

# Build the project
build:
	go build -o walk .

# Format the Go source files
fmt:
	go fmt ./...

# Vet the Go source files
vet:
	go vet ./...

# Run all checks (fmt, vet) and build
all: fmt vet build

# Clean build artifacts if any
clean:
	go clean

# Build the project for Windows
win:
	GOOS=windows go build -o walk.exe

# Deploy the Windows binary to the specified path
deploy: win
	cp ./walk.exe /mnt/c/Users/thundersoft/tool/
