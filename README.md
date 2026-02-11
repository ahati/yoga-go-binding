# Yoga Go Bindings

[![Go Reference](https://pkg.go.dev/badge/github.com/ahati/yoga-go-binding.svg)](https://pkg.go.dev/github.com/ahati/yoga-go-binding)
[![Go Report Card](https://goreportcard.com/badge/github.com/ahati/yoga-go-binding)](https://goreportcard.com/report/github.com/ahati/yoga-go-binding)

Go bindings for [Yoga](https://yogalayout.com/), a cross-platform layout engine that implements Flexbox. Yoga enables developers to build flexible and responsive layouts using the familiar Flexbox paradigm.

## Features

- Complete C API coverage (266 functions)
- Idiomatic Go API with proper error handling
- All Yoga enums with String() methods
- Callback support (Measure, Baseline, Dirtied, CloneNode)
- Thread-safe with proper memory management
- Comprehensive test suite (27 tests)

## Installation

```bash
go get github.com/ahati/yoga-go-binding
```

### Prerequisites

- Go 1.21 or later
- C++ compiler (g++ or clang++)
- CMake 3.13+ (for building Yoga from source)

## Building

The package includes a pre-built static library. Use the Makefile for common tasks:

```bash
# Build the package
make build

# Run tests
make test

# Run tests with coverage
make coverage

# Run all checks (format, vet, test)
make check

# Run the example
make example

# Show all available commands
make help
```

### Rebuilding Yoga from Source

If you need to rebuild the Yoga library:

```bash
# Clone the Yoga repository
git clone --depth 1 https://github.com/facebook/yoga.git third_party/yoga

# Rebuild the library
make rebuild-yoga
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/ahati/yoga-go-binding"
)

func main() {
    // Create a root node
    root := yoga.NewNode()
    defer root.Free()
    
    root.SetWidth(100)
    root.SetHeight(100)
    
    // Create a child with flex grow
    child := yoga.NewNode()
    child.SetFlexGrow(1)
    root.InsertChild(child, 0)
    
    // Calculate layout
    root.CalculateLayout(yoga.Undefined, yoga.Undefined, yoga.DirectionLTR)
    
    // Get results
    fmt.Printf("Child layout: %.1f x %.1f\n", 
        child.LayoutWidth(), child.LayoutHeight())
}
```

## API Documentation

### Node Operations

```go
// Create nodes
root := yoga.NewNode()
child := yoga.NewNodeWithConfig(config)

// Build hierarchy
root.InsertChild(child, 0)
root.RemoveChild(child)

// Style properties
root.SetWidth(100)
root.SetHeight(100)
root.SetFlexDirection(yoga.FlexDirectionRow)
root.SetJustifyContent(yoga.JustifyCenter)
root.SetAlignItems(yoga.AlignCenter)

// Layout
dir := yoga.DirectionLTR
root.CalculateLayout(availableWidth, availableHeight, dir)

// Get results
width := root.LayoutWidth()
height := root.LayoutHeight()
left := root.LayoutLeft()
top := root.LayoutTop()
```

### Style Properties

All Yoga style properties are supported:

- **Flex**: `SetFlex()`, `SetFlexGrow()`, `SetFlexShrink()`, `SetFlexBasis()`
- **Dimensions**: `SetWidth()`, `SetHeight()`, `SetMinWidth()`, `SetMaxWidth()`, etc.
- **Position**: `SetPosition()`, `SetPositionType()`
- **Spacing**: `SetMargin()`, `SetPadding()`, `SetBorder()`
- **Layout**: `SetFlexDirection()`, `SetJustifyContent()`, `SetAlignItems()`, `SetWrap()`

All setters have corresponding getters and support various units:
- Points: `SetWidth(100)`
- Percent: `SetWidthPercent(50)`
- Auto: `SetWidthAuto()`

### Callbacks

```go
// Custom measure function (for text nodes, etc.)
node.SetMeasureFunc(func(n *yoga.Node, width float32, widthMode yoga.MeasureMode, 
    height float32, heightMode yoga.MeasureMode) yoga.Size {
    return yoga.Size{Width: 100, Height: 50}
})

// Baseline alignment
node.SetBaselineFunc(func(n *yoga.Node, width, height float32) float32 {
    return 20 // baseline offset
})

// Dirty tracking
node.SetDirtiedFunc(func(n *yoga.Node) {
    fmt.Println("Node became dirty")
})
```

### Configuration

```go
config := yoga.NewConfig()
defer config.Free()

config.SetPointScaleFactor(2.0) // For high DPI
cfg.SetUseWebDefaults(true)     // Web-compatible defaults
cfg.SetErrata(yoga.ErrataClassic) // Compatibility mode

node := yoga.NewNodeWithConfig(config)
```

## Examples

See the [examples](examples/) directory for more complete examples:

- [basic](examples/basic/) - Basic layout example
- [flexbox](examples/flexbox/) - Flexbox properties
- [callbacks](examples/callbacks/) - Using callbacks

## Testing

```bash
# Run all tests
make test

# Run with coverage report
make coverage

# Run with verbose output
go test -v ./...
```

## Performance

The bindings are thin wrappers around the C++ Yoga library with minimal overhead:
- Direct C function calls via CGO
- No unnecessary allocations
- Thread-safe callback system

## License

MIT License - see [LICENSE](LICENSE) file.

Yoga is © Meta Platforms, Inc. and licensed under the MIT license.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Acknowledgments

- [Yoga](https://yogalayout.com/) - The original C++ layout engine by Meta
- [CGO](https://golang.org/cmd/cgo/) - Go's FFI for C integration
