# Yoga Go Bindings - Makefile
# Provides convenient commands for building, testing, and development

.PHONY: all build test clean install lint fmt vet check example coverage help release

# Default target
all: build test

# Build the package
build:
	@echo "Building Yoga Go bindings..."
	go build -v .
	@echo "Build complete!"

# Run all tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	go test -cover ./...
	@echo ""
	@echo "Generating coverage report..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report saved to coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f coverage.out coverage.html
	go clean -cache
	@echo "Clean complete!"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Run the basic example
example:
	@echo "Running basic example..."
	cd examples/basic && go run .

# Format Go code
fmt:
	@echo "Formatting Go code..."
	go fmt ./...

# Run go vet
vet:
	@echo "Running go vet..."
	go vet ./...

# Run linter (requires golangci-lint)
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, running go vet instead..."; \
		go vet ./...; \
	fi

# Run all checks (fmt, vet, test)
check: fmt vet test
	@echo "All checks passed!"

# Install the package
install:
	@echo "Installing Yoga Go bindings..."
	go install .
	@echo "Installation complete!"

# Rebuild the Yoga library from source (requires Yoga source)
rebuild-yoga:
	@echo "Rebuilding Yoga library from source..."
	@if [ ! -d "third_party/yoga" ]; then \
		echo "Yoga source not found. Cloning..."; \
		git clone --depth 1 https://github.com/facebook/yoga.git third_party/yoga; \
	fi
	mkdir -p third_party/yoga/build
	cd third_party/yoga/build && \
		g++ -c -std=c++20 -I.. -fPIC -fexceptions -frtti -fno-omit-frame-pointer -O2 -Wall \
		../yoga/*.cpp ../yoga/**/*.cpp 2>/dev/null || \
		g++ -c -std=c++20 -I.. -fPIC -fexceptions -frtti -fno-omit-frame-pointer -O2 -Wall \
		../yoga/*.cpp 2>/dev/null || \
		g++ -c -std=c++20 -I.. -fPIC -fexceptions -frtti -fno-omit-frame-pointer -O2 -Wall \
		../yoga/YG*.cpp ../yoga/algorithm/*.cpp ../yoga/config/*.cpp ../yoga/debug/*.cpp ../yoga/event/*.cpp ../yoga/node/*.cpp
	ar rcs lib/libyogacore.a third_party/yoga/build/*.o
	@echo "Yoga library rebuilt!"

# Display help
help:
	@echo "Yoga Go Bindings - Available Targets"
	@echo "======================================"
	@echo ""
	@echo "Build & Test:"
	@echo "  make build       - Build the package"
	@echo "  make test        - Run all tests"
	@echo "  make coverage    - Run tests with coverage report"
	@echo "  make example     - Run the basic example"
	@echo ""
	@echo "Code Quality:"
	@echo "  make fmt         - Format Go code"
	@echo "  make vet         - Run go vet"
	@echo "  make lint        - Run linter (golangci-lint)"
	@echo "  make check       - Run fmt, vet, and test"
	@echo ""
	@echo "Maintenance:"
	@echo "  make clean       - Clean build artifacts"
	@echo "  make deps        - Install dependencies"
	@echo "  make install     - Install the package"
	@echo "  make rebuild-yoga- Rebuild Yoga library from source"
	@echo ""
	@echo "Release:"
	@echo "  make release VERSION=v0.2.0  - Create a new GitHub release"
	@echo ""
	@echo "Other:"
	@echo "  make all         - Build and test (default)"
	@echo "  make help        - Show this help message"

# CI/CD targets
ci: deps check coverage
	@echo "CI pipeline complete!"

# Release target
release:
	@if [ -z "$(VERSION)" ]; then \
		echo "Error: VERSION is required"; \
		echo "Usage: make release VERSION=v0.2.0"; \
		exit 1; \
	fi
	./scripts/release.sh $(VERSION)

# Development target (watch for changes)
dev:
	@echo "Starting development mode..."
	@echo "Install entr or reflex for file watching:"
	@echo "  go install github.com/cespare/reflex@latest"
	@if command -v reflex >/dev/null 2>&1; then \
		reflex -r '\.go$$' make test; \
	else \
		echo "reflex not installed. Run 'make test' manually."; \
	fi
