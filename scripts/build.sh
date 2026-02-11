#!/bin/bash
set -e

echo "Building Yoga Go Bindings..."

# Check for required tools
command -v go >/dev/null 2>&1 || { echo "Go is required but not installed. Aborting." >&2; exit 1; }
command -v g++ >/dev/null 2>&1 || { echo "g++ is required but not installed. Aborting." >&2; exit 1; }

# Build the package
echo "Building package..."
go build -v .

# Run tests
echo "Running tests..."
go test -v .

echo "Build completed successfully!"
