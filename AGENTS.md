# Agent Instructions for Yoga Go Bindings

This document provides guidance for AI agents and developers working on the Yoga Go bindings project.

## Project Overview

This is a **complete CGO binding** for the [Yoga](https://yogalayout.com/) layout engine - a cross-platform Flexbox implementation by Meta. The binding provides Go-native access to all 266 C API functions.

## Quick Start for Agents

```bash
# Build and test
make build
make test

# Run example
make example

# Full check
make check
```

## Project Structure

```
yoga-go-binding/
├── *.go              # Go source files (7 files)
├── include/yoga/     # Yoga C headers (9 headers)
├── lib/              # Pre-built static library
├── examples/         # Example applications
├── scripts/          # Build scripts
├── Makefile          # Build orchestration
└── README.md         # User documentation
```

## Key Go Files

- **yoga.go** - Core types, Undefined constant, utility functions
- **enums.go** - All 18 Yoga enum types with String() methods
- **config.go** - Config management (point scale, web defaults, errata)
- **node.go** - Node lifecycle, hierarchy, layout operations
- **style.go** - All 70+ style properties (flex, dimensions, spacing, etc.)
- **callbacks.go** - Go↔C callback bridge (measure, baseline, dirtied, clone)
- **yoga_test.go** - 27 comprehensive tests

## Build System

### CGO Directives (in yoga.go)

```go
// #cgo CFLAGS: -I${SRCDIR}/include
// #cgo CXXFLAGS: -I${SRCDIR}/include -std=c++20 -fexceptions -frtti -O2 -Wall
// #cgo LDFLAGS: -L${SRCDIR}/lib -lyogacore -lstdc++ -lm
```

**Important:** Uses local include and lib directories, not system paths.

### Library Details

- **File:** `lib/libyogacore.a` (440KB)
- **Built from:** 18 C++ source files from Yoga
- **Compiler flags:** C++20, exceptions enabled, RTTI enabled
- **Link flags:** `-lstdc++ -lm` (math library required)

## Adding New Yoga Functions

If you need to wrap a Yoga C function that's not yet exposed:

1. **Find the C function** in `include/yoga/*.h`
2. **Add Go wrapper** in appropriate file:
   - Node operations → `node.go`
   - Style properties → `style.go`
   - Config settings → `config.go`
   - Enums → `enums.go`
3. **Follow existing patterns:**
   ```go
   // C function: YGNodeSetWidth(YGNodeRef, float)
   func (n *Node) SetWidth(width float32) {
       C.YGNodeStyleSetWidth(n.node, C.float(width))
   }
   
   // C function: YGNodeStyleGetWidth(YGNodeConstRef)
   func (n *Node) Width() Value {
       return fromCValue(C.YGNodeStyleGetWidth(n.node))
   }
   ```
4. **Add test** in `yoga_test.go`
5. **Run tests:** `make test`

## Testing Guidelines

### Running Tests

```bash
# All tests
make test

# With coverage
make coverage

# Specific test
go test -v -run TestCalculateLayout
```

### Writing Tests

```go
func TestNewFeature(t *testing.T) {
    node := yoga.NewNode()
    defer node.Free()
    
    // Set properties
    node.SetWidth(100)
    
    // Calculate layout
    node.CalculateLayout(yoga.Undefined, yoga.Undefined, yoga.DirectionLTR)
    
    // Assert results
    assert.Equal(t, float32(100), node.LayoutWidth())
}
```

### Important Test Notes

- **Always call `defer node.Free()`** to prevent memory leaks
- **Use `yoga.Undefined`** for unconstrained dimensions
- **Test both getter and setter** for new properties
- **Edge cases:** Test with different units (points, percent, auto)

## Callback Implementation

Callbacks require special handling via C bridge functions:

```go
// In callbacks.go C section:
static YGSize measureCallback(YGNodeConstRef node, ...) {
    return goMeasureCallback(node, ...);
}

// In callbacks.go Go section:
//export goMeasureCallback
func goMeasureCallback(...) C.YGSize {
    // Call user-provided Go function
}

// Public API:
func (n *Node) SetMeasureFunc(fn MeasureFunc) {
    // Store in map and enable C callback
}
```

**Never modify callback logic without updating both C and Go sides.**

## Common Issues

### Deprecation Warnings

You'll see warnings about `YGNodeCanUseCachedMeasurement` - this is **expected and safe**. The function is deprecated by Yoga but kept for compatibility. To suppress:

```bash
make build 2>&1 | grep -v deprecated
```

### CGO Build Errors

If you see "undefined reference" errors:
1. Check that `lib/libyogacore.a` exists
2. Verify CGO LDFLAGS points to correct path
3. Ensure `-lstdc++ -lm` are included

### Missing Headers

Headers are in `include/yoga/` (not directly in `include/`). The CFLAGS use `-I${SRCDIR}/include` so Yoga headers are accessed as `<yoga/Yoga.h>`.

## Code Style

### Naming Conventions

- **Go style:** PascalCase for exported functions
- **C conventions:** Preserve Yoga's YG prefix in C calls only
- **Getters:** Omit "Get" prefix (e.g., `node.Width()` not `node.GetWidth()`)
- **Setters:** Use "Set" prefix (e.g., `node.SetWidth()`)

### Value Types

```go
// Float values
func (n *Node) SetWidth(width float32)     // setter
func (n *Node) Width() Value               // getter returns Value type

// Enum values  
func (n *Node) SetDirection(d Direction)    // setter takes Go enum
func (n *Node) Direction() Direction        // getter returns Go enum

// Boolean values
func (n *Node) SetFlexGrow(grow float32)   // float, not bool
func (n *Node) HasMeasureFunc() bool       // boolean check
```

### Memory Management

- Use `runtime.SetFinalizer()` for automatic cleanup
- Always provide explicit `Free()` method
- Use `FreeRecursive()` for nodes with children
- Never call C functions after `Free()`

## Performance Considerations

### CGO Overhead

- CGO calls have ~100ns overhead
- Minimize calls in hot loops
- Batch operations when possible (e.g., `SetChildren()` vs multiple `InsertChild()`)

### Memory

- Yoga nodes are C++ objects - Go's GC doesn't manage them
- Always use `defer node.Free()` or risk memory leaks
- Callbacks hold references - clear them with `SetMeasureFunc(nil)`

## Updating Yoga Version

To update to a newer Yoga release:

1. **Download new headers:**
   ```bash
   cp /path/to/new/yoga/*.h include/yoga/
   ```

2. **Rebuild library:**
   ```bash
   make rebuild-yoga
   ```

3. **Check for API changes:**
   ```bash
   # Compare old vs new headers
   diff -u old/YGNode.h include/yoga/YGNode.h
   ```

4. **Update bindings** for any new/removed functions

5. **Run tests:**
   ```bash
   make check
   ```

## CI/CD Integration

For automated builds:

```yaml
# Example GitHub Actions
- name: Build and Test
  run: |
    make ci  # Runs: deps + check + coverage

- name: Upload Coverage
  uses: actions/upload-artifact@v3
  with:
    name: coverage-report
    path: coverage.html
```

## Useful Commands

```bash
# Full development cycle
make clean && make check && make example

# Quick test during development
go test -v -run TestNewNode .

# Build with verbose CGO output
go build -x .

# Check for missing symbols
nm lib/libyogacore.a | grep " T YG" | wc -l  # Should be ~266

# Verify header integrity
ls include/yoga/*.h | wc -l  # Should be 9
```

## Resources

- **Yoga Documentation:** https://yogalayout.com/
- **Yoga GitHub:** https://github.com/facebook/yoga
- **Go CGO:** https://golang.org/cmd/cgo/
- **Project README:** ./README.md
- **Changelog:** ./CHANGELOG.md

## Questions?

Check the existing tests in `yoga_test.go` - they demonstrate usage of almost every feature. If you're unsure about a Yoga concept, refer to the [Yoga documentation](https://yogalayout.com/docs) for the C++ API behavior.
