package yoga

/*
#include <yoga/Yoga.h>
#include <stdlib.h>

// Forward declarations for Go callbacks
extern void goDirtiedCallback(YGNodeConstRef node);
extern YGSize goMeasureCallback(YGNodeConstRef node, float width, YGMeasureMode widthMode, float height, YGMeasureMode heightMode);
extern float goBaselineCallback(YGNodeConstRef node, float width, float height);
extern YGNodeRef goCloneNodeCallback(YGNodeConstRef oldNode, YGNodeConstRef owner, size_t childIndex);

// C wrapper callbacks
static void dirtiedCallback(YGNodeConstRef node) {
    goDirtiedCallback(node);
}

static YGSize measureCallback(YGNodeConstRef node, float width, YGMeasureMode widthMode, float height, YGMeasureMode heightMode) {
    return goMeasureCallback(node, width, widthMode, height, heightMode);
}

static float baselineCallback(YGNodeConstRef node, float width, float height) {
    return goBaselineCallback(node, width, height);
}

static YGNodeRef cloneNodeCallback(YGNodeConstRef oldNode, YGNodeConstRef owner, size_t childIndex) {
    return goCloneNodeCallback(oldNode, owner, childIndex);
}

// Helper functions to set callbacks
static void setDirtiedFunc(YGNodeRef node) {
    YGNodeSetDirtiedFunc(node, dirtiedCallback);
}

static void setMeasureFunc(YGNodeRef node) {
    YGNodeSetMeasureFunc(node, measureCallback);
}

static void setBaselineFunc(YGNodeRef node) {
    YGNodeSetBaselineFunc(node, baselineCallback);
}

static void setCloneNodeFunc(YGConfigRef config) {
    YGConfigSetCloneNodeFunc(config, cloneNodeCallback);
}

// Helper to clear callbacks
static void clearDirtiedFunc(YGNodeRef node) {
    YGNodeSetDirtiedFunc(node, NULL);
}

static void clearMeasureFunc(YGNodeRef node) {
    YGNodeSetMeasureFunc(node, NULL);
}

static void clearBaselineFunc(YGNodeRef node) {
    YGNodeSetBaselineFunc(node, NULL);
}

static void clearCloneNodeFunc(YGConfigRef config) {
    YGConfigSetCloneNodeFunc(config, NULL);
}
*/
import "C"
import (
	"sync"
	"unsafe"
)

// Callback type definitions
type (
	// DirtiedFunc is called when a node becomes dirty
	DirtiedFunc func(node *Node)

	// MeasureFunc is called to measure a node's content
	MeasureFunc func(node *Node, width float32, widthMode MeasureMode, height float32, heightMode MeasureMode) Size

	// BaselineFunc is called to determine text baseline
	BaselineFunc func(node *Node, width, height float32) float32

	// CloneNodeFunc is called to clone a node during layout
	CloneNodeFunc func(oldNode *Node, owner *Node, childIndex int) *Node
)

var (
	dirtiedFuncs   = make(map[uintptr]DirtiedFunc)
	measureFuncs   = make(map[uintptr]MeasureFunc)
	baselineFuncs  = make(map[uintptr]BaselineFunc)
	cloneNodeFuncs = make(map[uintptr]CloneNodeFunc)
	callbacksMutex sync.RWMutex
)

//export goDirtiedCallback
func goDirtiedCallback(node C.YGNodeConstRef) {
	ptr := uintptr(unsafe.Pointer(node))
	callbacksMutex.RLock()
	fn, ok := dirtiedFuncs[ptr]
	callbacksMutex.RUnlock()
	if ok && fn != nil {
		fn(&Node{node: C.YGNodeRef(node)})
	}
}

//export goMeasureCallback
func goMeasureCallback(node C.YGNodeConstRef, width C.float, widthMode C.YGMeasureMode, height C.float, heightMode C.YGMeasureMode) C.YGSize {
	ptr := uintptr(unsafe.Pointer(node))
	callbacksMutex.RLock()
	fn, ok := measureFuncs[ptr]
	callbacksMutex.RUnlock()
	if ok && fn != nil {
		size := fn(&Node{node: C.YGNodeRef(node)}, float32(width), MeasureMode(widthMode), float32(height), MeasureMode(heightMode))
		return toCSize(size)
	}
	return C.YGSize{width: 0, height: 0}
}

//export goBaselineCallback
func goBaselineCallback(node C.YGNodeConstRef, width C.float, height C.float) C.float {
	ptr := uintptr(unsafe.Pointer(node))
	callbacksMutex.RLock()
	fn, ok := baselineFuncs[ptr]
	callbacksMutex.RUnlock()
	if ok && fn != nil {
		return C.float(fn(&Node{node: C.YGNodeRef(node)}, float32(width), float32(height)))
	}
	return 0
}

//export goCloneNodeCallback
func goCloneNodeCallback(oldNode C.YGNodeConstRef, owner C.YGNodeConstRef, childIndex C.size_t) C.YGNodeRef {
	ptr := uintptr(unsafe.Pointer(oldNode))
	callbacksMutex.RLock()
	fn, ok := cloneNodeFuncs[ptr]
	callbacksMutex.RUnlock()
	if ok && fn != nil {
		var ownerObj *Node
		if owner != nil {
			ownerObj = &Node{node: C.YGNodeRef(owner)}
		}
		newNode := fn(&Node{node: C.YGNodeRef(oldNode)}, ownerObj, int(childIndex))
		if newNode != nil {
			return newNode.node
		}
	}
	return nil
}

// SetDirtiedFunc sets the dirtied callback for this node.
func (n *Node) SetDirtiedFunc(fn DirtiedFunc) {
	ptr := uintptr(unsafe.Pointer(n.node))
	callbacksMutex.Lock()
	defer callbacksMutex.Unlock()

	if fn != nil {
		dirtiedFuncs[ptr] = fn
		C.setDirtiedFunc(n.node)
	} else {
		delete(dirtiedFuncs, ptr)
		C.clearDirtiedFunc(n.node)
	}
}

// DirtiedFunc returns the currently set dirtied callback (or nil if none).
func (n *Node) DirtiedFunc() DirtiedFunc {
	ptr := uintptr(unsafe.Pointer(n.node))
	callbacksMutex.RLock()
	defer callbacksMutex.RUnlock()
	return dirtiedFuncs[ptr]
}

// SetMeasureFunc sets the measure callback for this node.
func (n *Node) SetMeasureFunc(fn MeasureFunc) {
	ptr := uintptr(unsafe.Pointer(n.node))
	callbacksMutex.Lock()
	defer callbacksMutex.Unlock()

	if fn != nil {
		measureFuncs[ptr] = fn
		C.setMeasureFunc(n.node)
	} else {
		delete(measureFuncs, ptr)
		C.clearMeasureFunc(n.node)
	}
}

// SetBaselineFunc sets the baseline callback for this node.
func (n *Node) SetBaselineFunc(fn BaselineFunc) {
	ptr := uintptr(unsafe.Pointer(n.node))
	callbacksMutex.Lock()
	defer callbacksMutex.Unlock()

	if fn != nil {
		baselineFuncs[ptr] = fn
		C.setBaselineFunc(n.node)
	} else {
		delete(baselineFuncs, ptr)
		C.clearBaselineFunc(n.node)
	}
}

// SetCloneNodeFunc sets the clone node callback for this config.
func (c *Config) SetCloneNodeFunc(fn CloneNodeFunc) {
	ptr := uintptr(unsafe.Pointer(c.config))
	callbacksMutex.Lock()
	defer callbacksMutex.Unlock()

	if fn != nil {
		cloneNodeFuncs[ptr] = fn
		C.setCloneNodeFunc(c.config)
	} else {
		delete(cloneNodeFuncs, ptr)
		C.clearCloneNodeFunc(c.config)
	}
}
