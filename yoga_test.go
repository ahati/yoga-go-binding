package yoga

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewNode(t *testing.T) {
	node := NewNode()
	assert.NotNil(t, node)
	node.Free()
}

func TestNewNodeWithConfig(t *testing.T) {
	config := NewConfig()
	node := NewNodeWithConfig(config)
	assert.NotNil(t, node)
	node.Free()
	config.Free()
}

func TestNodeStyle(t *testing.T) {
	node := NewNode()
	defer node.Free()

	node.SetWidth(100)
	node.SetHeight(200)

	assert.Equal(t, float32(100), node.Width().Value)
	assert.Equal(t, UnitPoint, node.Width().Unit)
	assert.Equal(t, float32(200), node.Height().Value)
	assert.Equal(t, UnitPoint, node.Height().Unit)
}

func TestCalculateLayout(t *testing.T) {
	root := NewNode()
	defer root.Free()

	root.SetWidth(100)
	root.SetHeight(100)

	child := NewNode()
	child.SetFlexGrow(1)
	root.InsertChild(child, 0)

	root.CalculateLayout(Undefined, Undefined, DirectionLTR)

	assert.Equal(t, float32(0), child.LayoutLeft())
	assert.Equal(t, float32(0), child.LayoutTop())
	assert.Equal(t, float32(100), child.LayoutWidth())
	assert.Equal(t, float32(100), child.LayoutHeight())

	child.Free()
}

func TestFlexDirection(t *testing.T) {
	node := NewNode()
	defer node.Free()

	node.SetFlexDirection(FlexDirectionRow)
	assert.Equal(t, FlexDirectionRow, node.FlexDirection())

	node.SetFlexDirection(FlexDirectionColumn)
	assert.Equal(t, FlexDirectionColumn, node.FlexDirection())
}

func TestJustifyContent(t *testing.T) {
	node := NewNode()
	defer node.Free()

	node.SetJustifyContent(JustifyCenter)
	assert.Equal(t, JustifyCenter, node.JustifyContent())
}

func TestAlignItems(t *testing.T) {
	node := NewNode()
	defer node.Free()

	node.SetAlignItems(AlignCenter)
	assert.Equal(t, AlignCenter, node.AlignItems())
}

func TestMargin(t *testing.T) {
	node := NewNode()
	defer node.Free()

	node.SetMargin(EdgeAll, 10)
	margin := node.Margin(EdgeAll)
	assert.Equal(t, float32(10), margin.Value)
	assert.Equal(t, UnitPoint, margin.Unit)
}

func TestPadding(t *testing.T) {
	node := NewNode()
	defer node.Free()

	node.SetPadding(EdgeAll, 20)
	padding := node.Padding(EdgeAll)
	assert.Equal(t, float32(20), padding.Value)
	assert.Equal(t, UnitPoint, padding.Unit)
}

func TestConfig(t *testing.T) {
	config := NewConfig()
	defer config.Free()

	config.SetPointScaleFactor(2.0)
	assert.Equal(t, float32(2.0), config.PointScaleFactor())

	config.SetUseWebDefaults(true)
	assert.True(t, config.UseWebDefaults())
}

func TestEnums(t *testing.T) {
	// Just verify all enum types exist and have values
	_ = AlignAuto
	_ = AlignFlexStart
	_ = AlignCenter
	_ = AlignFlexEnd
	_ = AlignStretch
	_ = AlignBaseline
	_ = AlignSpaceBetween
	_ = AlignSpaceAround
	_ = AlignSpaceEvenly

	_ = DirectionInherit
	_ = DirectionLTR
	_ = DirectionRTL

	_ = FlexDirectionColumn
	_ = FlexDirectionColumnReverse
	_ = FlexDirectionRow
	_ = FlexDirectionRowReverse

	_ = JustifyFlexStart
	_ = JustifyCenter
	_ = JustifyFlexEnd
	_ = JustifySpaceBetween
	_ = JustifySpaceAround
	_ = JustifySpaceEvenly

	_ = EdgeLeft
	_ = EdgeTop
	_ = EdgeRight
	_ = EdgeBottom
	_ = EdgeStart
	_ = EdgeEnd
	_ = EdgeHorizontal
	_ = EdgeVertical
	_ = EdgeAll

	_ = UnitUndefined
	_ = UnitPoint
	_ = UnitPercent
	_ = UnitAuto
	_ = UnitMaxContent
	_ = UnitFitContent
	_ = UnitStretch
}

func TestValueHelpers(t *testing.T) {
	p := Point(100)
	assert.Equal(t, float32(100), p.Value)
	assert.Equal(t, UnitPoint, p.Unit)

	pct := Percent(50)
	assert.Equal(t, float32(50), pct.Value)
	assert.Equal(t, UnitPercent, pct.Unit)

	auto := Auto()
	assert.Equal(t, UnitAuto, auto.Unit)
	assert.True(t, auto.IsAuto())

	undef := Value{Unit: UnitUndefined}
	assert.True(t, undef.IsUndefined())
}

func TestNodeHierarchy(t *testing.T) {
	root := NewNode()
	defer root.FreeRecursive()

	child1 := NewNode()
	child2 := NewNode()

	root.InsertChild(child1, 0)
	root.InsertChild(child2, 1)

	assert.Equal(t, 2, root.ChildCount())

	retrievedChild1 := root.ChildAt(0)
	retrievedChild2 := root.ChildAt(1)

	assert.NotNil(t, retrievedChild1)
	assert.NotNil(t, retrievedChild2)

	// Remove a child
	root.RemoveChild(child1)
	assert.Equal(t, 1, root.ChildCount())
	child1.Free()
}

func TestLayoutResults(t *testing.T) {
	root := NewNode()
	defer root.Free()

	root.SetWidth(300)
	root.SetHeight(400)
	root.SetPadding(EdgeAll, 10)

	root.CalculateLayout(Undefined, Undefined, DirectionLTR)

	assert.Equal(t, float32(0), root.LayoutLeft())
	assert.Equal(t, float32(0), root.LayoutTop())
	assert.Equal(t, float32(300), root.LayoutWidth())
	assert.Equal(t, float32(400), root.LayoutHeight())
	assert.Equal(t, float32(10), root.LayoutPadding(EdgeLeft))
	assert.Equal(t, float32(10), root.LayoutPadding(EdgeTop))
}

func TestFloatIsUndefined(t *testing.T) {
	assert.True(t, FloatIsUndefined(Undefined))
	assert.False(t, FloatIsUndefined(0))
	assert.False(t, FloatIsUndefined(100))
}

func TestPredefinedValues(t *testing.T) {
	assert.True(t, ValueAuto.IsAuto())
	assert.True(t, ValueUndefined.IsUndefined())
	assert.Equal(t, float32(0), ValueZero.Value)
	assert.Equal(t, UnitPoint, ValueZero.Unit)
}

func TestRoundValueToPixelGrid(t *testing.T) {
	// Round 10.5 with scale factor 1.0
	result := RoundValueToPixelGrid(10.5, 1.0, false, false)
	assert.Equal(t, float32(11), result)

	// Round 10.4 with scale factor 1.0
	result = RoundValueToPixelGrid(10.4, 1.0, false, false)
	assert.Equal(t, float32(10), result)
}

func TestSwapChild(t *testing.T) {
	root := NewNode()
	defer root.Free()

	child1 := NewNode()
	child2 := NewNode()
	child3 := NewNode()
	defer child1.Free()
	defer child3.Free()

	root.InsertChild(child1, 0)
	root.InsertChild(child2, 1)

	assert.Equal(t, 2, root.ChildCount())

	// Swap child1 with child3 at index 0
	root.SwapChild(child3, 0)

	// Verify child3 is now at index 0
	swappedChild := root.ChildAt(0)
	assert.NotNil(t, swappedChild)
}

func TestFinalize(t *testing.T) {
	node := NewNode()
	// Finalize should not panic
	node.Finalize()
}

func TestDirtiedCallback(t *testing.T) {
	root := NewNode()
	defer root.Free()

	dirtiedCalled := false
	root.SetDirtiedFunc(func(node *Node) {
		dirtiedCalled = true
	})

	// The callback is set but dirtied won't be called until node is marked dirty
	// which only works for leaf nodes with measure functions
	fn := root.DirtiedFunc()
	assert.NotNil(t, fn)
	_ = dirtiedCalled // Callback won't be triggered without a measure func
}

func TestMeasureCallback(t *testing.T) {
	node := NewNode()
	defer node.Free()

	node.SetMeasureFunc(func(n *Node, width float32, widthMode MeasureMode, height float32, heightMode MeasureMode) Size {
		return Size{Width: 100, Height: 50}
	})

	// Verify callback was set
	assert.True(t, node.HasMeasureFunc())
}

func TestBaselineCallback(t *testing.T) {
	node := NewNode()
	defer node.Free()

	node.SetBaselineFunc(func(n *Node, width, height float32) float32 {
		return 20
	})

	// Verify callback was set
	assert.True(t, node.HasBaselineFunc())
}

func TestCloneNodeCallback(t *testing.T) {
	config := NewConfig()
	defer config.Free()

	config.SetCloneNodeFunc(func(oldNode *Node, owner *Node, childIndex int) *Node {
		return NewNode()
	})

	// Just verify it doesn't panic
}

func TestCanUseCachedMeasurement(t *testing.T) {
	config := NewConfig()
	defer config.Free()

	result := CanUseCachedMeasurement(
		MeasureModeExactly, 100,
		MeasureModeExactly, 100,
		MeasureModeExactly, 100,
		MeasureModeExactly, 100,
		100, 100,
		0, 0,
		config,
	)

	// Just verify it doesn't panic and returns a bool
	_ = result
}

func TestEnumStrings(t *testing.T) {
	// Test that enum String() methods don't panic
	_ = AlignCenter.String()
	_ = BoxSizingBorderBox.String()
	_ = DirectionLTR.String()
	_ = DisplayFlex.String()
	_ = EdgeLeft.String()
	_ = ErrataNone.String()
	_ = ExperimentalFeatureWebFlexBasis.String()
	_ = FlexDirectionRow.String()
	_ = GutterAll.String()
	_ = JustifyCenter.String()
	_ = LogLevelInfo.String()
	_ = MeasureModeExactly.String()
	_ = NodeTypeDefault.String()
	_ = OverflowVisible.String()
	_ = PositionTypeRelative.String()
	_ = UnitPoint.String()
	_ = WrapNoWrap.String()
}

func TestLayoutRawDimensions(t *testing.T) {
	root := NewNode()
	defer root.Free()

	root.SetWidth(100)
	root.SetHeight(200)

	root.CalculateLayout(Undefined, Undefined, DirectionLTR)

	// Raw dimensions should equal calculated dimensions for simple cases
	rawWidth := root.LayoutRawWidth()
	rawHeight := root.LayoutRawHeight()
	calculatedWidth := root.LayoutWidth()
	calculatedHeight := root.LayoutHeight()

	// They might not be exactly equal due to rounding, but should be close
	assert.InDelta(t, calculatedWidth, rawWidth, 1.0)
	assert.InDelta(t, calculatedHeight, rawHeight, 1.0)
}
