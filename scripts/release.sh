#!/bin/bash
# GitHub Release Script for Yoga Go Bindings
# Usage: ./scripts/release.sh [version]
# Example: ./scripts/release.sh v0.2.0

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
REPO="ahati/yoga-go-binding"
DEFAULT_BRANCH="main"

# Functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if version is provided
if [ -z "$1" ]; then
    log_error "Version argument required!"
    echo "Usage: ./scripts/release.sh [version]"
    echo "Example: ./scripts/release.sh v0.2.0"
    exit 1
fi

VERSION="$1"

# Validate version format (should be vX.Y.Z)
if [[ ! "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    log_error "Invalid version format: $VERSION"
    echo "Version must follow semantic versioning: vX.Y.Z"
    echo "Examples: v0.1.0, v1.2.3, v2.0.0"
    exit 1
fi

log_info "Starting release process for $VERSION..."

# Check prerequisites
log_info "Checking prerequisites..."

# Check if we're in a git repository
if ! git rev-parse --git-dir > /dev/null 2>&1; then
    log_error "Not a git repository!"
    exit 1
fi

# Check if gh CLI is installed
if ! command -v gh &> /dev/null; then
    log_error "GitHub CLI (gh) not found!"
    echo "Install from: https://cli.github.com/"
    exit 1
fi

# Check if user is authenticated with gh
if ! gh auth status &> /dev/null; then
    log_error "Not authenticated with GitHub CLI!"
    echo "Run: gh auth login"
    exit 1
fi

# Check if we're on the default branch
CURRENT_BRANCH=$(git branch --show-current)
if [ "$CURRENT_BRANCH" != "$DEFAULT_BRANCH" ]; then
    log_warn "Not on $DEFAULT_BRANCH branch (currently on: $CURRENT_BRANCH)"
    read -p "Continue anyway? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log_info "Release cancelled"
        exit 0
    fi
fi

# Check for uncommitted changes
if ! git diff-index --quiet HEAD --; then
    log_warn "You have uncommitted changes!"
    git status --short
    read -p "Continue anyway? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log_info "Release cancelled"
        exit 0
    fi
fi

# Check if tag already exists
if git rev-parse "$VERSION" >/dev/null 2>&1; then
    log_error "Tag $VERSION already exists!"
    exit 1
fi

# Check if version is in CHANGELOG
if ! grep -q "\[$VERSION\]" CHANGELOG.md 2>/dev/null; then
    log_warn "Version $VERSION not found in CHANGELOG.md"
    read -p "Continue anyway? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log_info "Release cancelled"
        exit 0
    fi
fi

log_success "All prerequisites met!"

# Run full test suite
log_info "Running full test suite..."
make clean
make check

if [ $? -ne 0 ]; then
    log_error "Tests failed! Fix issues before releasing."
    exit 1
fi

log_success "All tests passed!"

# Build the project
log_info "Building project..."
make build

if [ $? -ne 0 ]; then
    log_error "Build failed!"
    exit 1
fi

log_success "Build successful!"

# Update version in go.mod if needed
log_info "Checking go.mod..."
if ! grep -q "module github.com/ahati/yoga-go-binding" go.mod; then
    log_error "go.mod doesn't contain expected module path!"
    exit 1
fi

# Generate release notes
log_info "Generating release notes..."
RELEASE_NOTES_FILE=$(mktemp)

cat > "$RELEASE_NOTES_FILE" << EOF
## Yoga Go Bindings $VERSION

### Installation

\`\`\`bash
go get github.com/ahati/yoga-go-binding@$VERSION
\`\`\`

### What's Changed

EOF

# Extract changelog section for this version
if grep -q "\[$VERSION\]" CHANGELOG.md; then
    # Extract content between this version and the next
    sed -n "/^## \[$VERSION\]/,/^## \[/p" CHANGELOG.md | sed '$d' >> "$RELEASE_NOTES_FILE"
else
    echo "See [CHANGELOG.md](https://github.com/$REPO/blob/main/CHANGELOG.md) for details." >> "$RELEASE_NOTES_FILE"
fi

# Add additional info
cat >> "$RELEASE_NOTES_FILE" << EOF

### Assets

- Pre-built static library: \`lib/libyogacore.a\`
- Full source code (zip)
- Full source code (tar.gz)

### Full Changelog

**Full Changelog**: https://github.com/$REPO/compare/$(git describe --tags --abbrev=0 2>/dev/null || echo "HEAD")...$VERSION

### Verification

\`\`\`bash
# Verify the release
go mod download github.com/ahati/yoga-go-binding@$VERSION
go get github.com/ahati/yoga-go-binding@$VERSION
\`\`\`
EOF

log_info "Release notes preview:"
echo "---"
cat "$RELEASE_NOTES_FILE"
echo "---"

read -p "Does this look correct? (y/N): " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    rm "$RELEASE_NOTES_FILE"
    log_info "Release cancelled"
    exit 0
fi

# Create and push tag
log_info "Creating git tag $VERSION..."
git tag -a "$VERSION" -m "Release $VERSION"

echo "Pushing tag to origin..."
git push origin "$VERSION"

log_success "Tag created and pushed!"

# Create GitHub release
log_info "Creating GitHub release..."

# Create release using gh CLI
gh release create "$VERSION" \
    --repo "$REPO" \
    --title "Yoga Go Bindings $VERSION" \
    --notes-file "$RELEASE_NOTES_FILE" \
    --verify-tag

if [ $? -ne 0 ]; then
    log_error "Failed to create GitHub release!"
    rm "$RELEASE_NOTES_FILE"
    exit 1
fi

# Cleanup
rm "$RELEASE_NOTES_FILE"

log_success "GitHub release $VERSION created successfully!"

# Print summary
echo ""
echo "========================================"
echo "Release Summary"
echo "========================================"
echo "Version: $VERSION"
echo "Tag: $VERSION"
echo "Branch: $CURRENT_BRANCH"
echo "Commit: $(git rev-parse --short HEAD)"
echo "Release URL: https://github.com/$REPO/releases/tag/$VERSION"
echo ""
echo "Next steps:"
echo "1. Verify the release at: https://github.com/$REPO/releases/tag/$VERSION"
echo "2. Update documentation if needed"
echo "3. Announce the release"
echo ""

log_success "Release complete! 🎉"
