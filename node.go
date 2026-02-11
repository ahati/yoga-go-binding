package yoga

// #include <yoga/Yoga.h>
import "C"
import (
	"runtime"
	"unsafe"
)

// Node represents a Yoga layout node.
type Node struct {
	node C.YGNodeRef
}

// NewNode creates a new Yoga node with default configuration.
func NewNode() *Node {
	n := &Node{node: C.YGNodeNew()}
	runtime.SetFinalizer(n, (*Node).Free)
	return n
}

// NewNodeWithConfig creates a new Yoga node with a custom configuration.
func NewNodeWithConfig(config *Config) *Node {
	n := &Node{node: C.YGNodeNewWithConfig(config.config)}
	runtime.SetFinalizer(n, (*Node).Free)
	return n
}

// Clone creates a copy of the node.
func (n *Node) Clone() *Node {
	return &Node{node: C.YGNodeClone(n.node)}
}

// Free releases the node and its resources.
func (n *Node) Free() {
	if n.node != nil {
		C.YGNodeFree(n.node)
		n.node = nil
	}
}

// FreeRecursive releases the node and all its children.
func (n *Node) FreeRecursive() {
	if n.node != nil {
		C.YGNodeFreeRecursive(n.node)
		n.node = nil
	}
}

// Reset resets the node to its default state.
func (n *Node) Reset() {
	C.YGNodeReset(n.node)
}

// CalculateLayout calculates the layout for this node tree.
func (n *Node) CalculateLayout(availableWidth, availableHeight float32, ownerDirection Direction) {
	C.YGNodeCalculateLayout(n.node, C.float(availableWidth), C.float(availableHeight), C.YGDirection(ownerDirection))
}

// HasNewLayout returns true if the node has new layout results.
func (n *Node) HasNewLayout() bool {
	return bool(C.YGNodeGetHasNewLayout(n.node))
}

// SetHasNewLayout sets whether the node's layout is considered new.
func (n *Node) SetHasNewLayout(hasNewLayout bool) {
	C.YGNodeSetHasNewLayout(n.node, C.bool(hasNewLayout))
}

// IsDirty returns true if the node's layout is dirty.
func (n *Node) IsDirty() bool {
	return bool(C.YGNodeIsDirty(n.node))
}

// MarkDirty marks the node as dirty.
func (n *Node) MarkDirty() {
	C.YGNodeMarkDirty(n.node)
}

// InsertChild adds a child node at the given index.
func (n *Node) InsertChild(child *Node, index int) {
	C.YGNodeInsertChild(n.node, child.node, C.size_t(index))
}

// RemoveChild removes a child node.
func (n *Node) RemoveChild(child *Node) {
	C.YGNodeRemoveChild(n.node, child.node)
}

// RemoveAllChildren removes all child nodes.
func (n *Node) RemoveAllChildren() {
	C.YGNodeRemoveAllChildren(n.node)
}

// SwapChild replaces the child at a given index with a new one.
func (n *Node) SwapChild(child *Node, index int) {
	C.YGNodeSwapChild(n.node, child.node, C.size_t(index))
}

// SetChildren sets all children from a slice of nodes.
func (n *Node) SetChildren(children []*Node) {
	if len(children) == 0 {
		return
	}
	childPtrs := make([]C.YGNodeRef, len(children))
	for i, child := range children {
		childPtrs[i] = child.node
	}
	C.YGNodeSetChildren(n.node, &childPtrs[0], C.size_t(len(children)))
}

// Finalize frees the node without disconnecting it from its owner or children.
func (n *Node) Finalize() {
	if n.node != nil {
		C.YGNodeFinalize(n.node)
		n.node = nil
	}
}

// ChildCount returns the number of child nodes.
func (n *Node) ChildCount() int {
	return int(C.YGNodeGetChildCount(n.node))
}

// ChildAt returns the child node at the given index.
func (n *Node) ChildAt(index int) *Node {
	child := C.YGNodeGetChild(n.node, C.size_t(index))
	if child == nil {
		return nil
	}
	return &Node{node: child}
}

// Owner returns the parent/owner of this node.
func (n *Node) Owner() *Node {
	owner := C.YGNodeGetOwner(n.node)
	if owner == nil {
		return nil
	}
	return &Node{node: owner}
}

// Parent returns the parent of this node.
func (n *Node) Parent() *Node {
	parent := C.YGNodeGetParent(n.node)
	if parent == nil {
		return nil
	}
	return &Node{node: parent}
}

// SetConfig sets a new config for this node.
func (n *Node) SetConfig(config *Config) {
	C.YGNodeSetConfig(n.node, config.config)
}

// Config returns the config set on this node.
func (n *Node) Config() *Config {
	return &Config{config: C.YGConfigRef(C.YGNodeGetConfig(n.node))}
}

// SetContext sets arbitrary context data on the node.
func (n *Node) SetContext(context unsafe.Pointer) {
	C.YGNodeSetContext(n.node, context)
}

// Context returns the context data set on the node.
func (n *Node) Context() unsafe.Pointer {
	return C.YGNodeGetContext(n.node)
}

// HasMeasureFunc returns true if a measure function is set.
func (n *Node) HasMeasureFunc() bool {
	return bool(C.YGNodeHasMeasureFunc(n.node))
}

// HasBaselineFunc returns true if a baseline function is set.
func (n *Node) HasBaselineFunc() bool {
	return bool(C.YGNodeHasBaselineFunc(n.node))
}

// SetIsReferenceBaseline sets whether this node is the reference baseline.
func (n *Node) SetIsReferenceBaseline(isReferenceBaseline bool) {
	C.YGNodeSetIsReferenceBaseline(n.node, C.bool(isReferenceBaseline))
}

// IsReferenceBaseline returns whether this node is the reference baseline.
func (n *Node) IsReferenceBaseline() bool {
	return bool(C.YGNodeIsReferenceBaseline(n.node))
}

// SetNodeType sets the node type.
func (n *Node) SetNodeType(nodeType NodeType) {
	C.YGNodeSetNodeType(n.node, C.YGNodeType(nodeType))
}

// NodeType returns the node type.
func (n *Node) NodeType() NodeType {
	return NodeType(C.YGNodeGetNodeType(n.node))
}

// SetAlwaysFormsContainingBlock sets whether this node always forms a containing block.
func (n *Node) SetAlwaysFormsContainingBlock(alwaysFormsContainingBlock bool) {
	C.YGNodeSetAlwaysFormsContainingBlock(n.node, C.bool(alwaysFormsContainingBlock))
}

// AlwaysFormsContainingBlock returns whether this node always forms a containing block.
func (n *Node) AlwaysFormsContainingBlock() bool {
	return bool(C.YGNodeGetAlwaysFormsContainingBlock(n.node))
}

// LayoutRawHeight returns the raw measured height before layout rounding.
func (n *Node) LayoutRawHeight() float32 {
	return float32(C.YGNodeLayoutGetRawHeight(n.node))
}

// LayoutRawWidth returns the raw measured width before layout rounding.
func (n *Node) LayoutRawWidth() float32 {
	return float32(C.YGNodeLayoutGetRawWidth(n.node))
}

// CanUseCachedMeasurement is a deprecated function that checks if cached measurement can be used.
// Deprecated: This function may be removed in a future version of Yoga.
func CanUseCachedMeasurement(
	widthMode MeasureMode,
	availableWidth float32,
	heightMode MeasureMode,
	availableHeight float32,
	lastWidthMode MeasureMode,
	lastAvailableWidth float32,
	lastHeightMode MeasureMode,
	lastAvailableHeight float32,
	lastComputedWidth float32,
	lastComputedHeight float32,
	marginRow float32,
	marginColumn float32,
	config *Config,
) bool {
	return bool(C.YGNodeCanUseCachedMeasurement(
		C.YGMeasureMode(widthMode),
		C.float(availableWidth),
		C.YGMeasureMode(heightMode),
		C.float(availableHeight),
		C.YGMeasureMode(lastWidthMode),
		C.float(lastAvailableWidth),
		C.YGMeasureMode(lastHeightMode),
		C.float(lastAvailableHeight),
		C.float(lastComputedWidth),
		C.float(lastComputedHeight),
		C.float(marginRow),
		C.float(marginColumn),
		config.config,
	))
}

// Layout getters

// LayoutLeft returns the left position after layout.
func (n *Node) LayoutLeft() float32 {
	return float32(C.YGNodeLayoutGetLeft(n.node))
}

// LayoutTop returns the top position after layout.
func (n *Node) LayoutTop() float32 {
	return float32(C.YGNodeLayoutGetTop(n.node))
}

// LayoutRight returns the right position after layout.
func (n *Node) LayoutRight() float32 {
	return float32(C.YGNodeLayoutGetRight(n.node))
}

// LayoutBottom returns the bottom position after layout.
func (n *Node) LayoutBottom() float32 {
	return float32(C.YGNodeLayoutGetBottom(n.node))
}

// LayoutWidth returns the width after layout.
func (n *Node) LayoutWidth() float32 {
	return float32(C.YGNodeLayoutGetWidth(n.node))
}

// LayoutHeight returns the height after layout.
func (n *Node) LayoutHeight() float32 {
	return float32(C.YGNodeLayoutGetHeight(n.node))
}

// LayoutDirection returns the direction after layout.
func (n *Node) LayoutDirection() Direction {
	return Direction(C.YGNodeLayoutGetDirection(n.node))
}

// LayoutHadOverflow returns true if layout had overflow.
func (n *Node) LayoutHadOverflow() bool {
	return bool(C.YGNodeLayoutGetHadOverflow(n.node))
}

// LayoutMargin returns the computed margin for an edge.
func (n *Node) LayoutMargin(edge Edge) float32 {
	return float32(C.YGNodeLayoutGetMargin(n.node, C.YGEdge(edge)))
}

// LayoutBorder returns the computed border for an edge.
func (n *Node) LayoutBorder(edge Edge) float32 {
	return float32(C.YGNodeLayoutGetBorder(n.node, C.YGEdge(edge)))
}

// LayoutPadding returns the computed padding for an edge.
func (n *Node) LayoutPadding(edge Edge) float32 {
	return float32(C.YGNodeLayoutGetPadding(n.node, C.YGEdge(edge)))
}
