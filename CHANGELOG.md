# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2024-02-11

### Added
- Initial release of Yoga Go bindings
- Complete C API coverage (266 functions)
- All Yoga enums with String() methods
- Callback support:
  - DirtiedFunc for tracking dirty nodes
  - MeasureFunc for custom node measurement
  - BaselineFunc for text baseline alignment
  - CloneNodeFunc for node cloning during layout
- Thread-safe implementation with proper memory management
- Comprehensive test suite with 27 tests
- Pre-built static library (libyogacore.a)
- Example application demonstrating basic layout
- Build scripts and documentation

### API
- Node lifecycle: NewNode, NewNodeWithConfig, Clone, Free, FreeRecursive, Finalize
- Node hierarchy: InsertChild, RemoveChild, RemoveAllChildren, SwapChild, SetChildren
- Layout calculation: CalculateLayout with all result getters
- Style properties: All 70+ style getters/setters
- Configuration: Config with point scale factor, web defaults, errata settings
- Utilities: FloatIsUndefined, RoundValueToPixelGrid, Undefined constant

[0.1.0]: https://github.com/opentui/yoga-go/releases/tag/v0.1.0
