package yoga

// #include <yoga/Yoga.h>
import "C"

// Align represents how items are aligned along the cross axis.
type Align int

const (
	AlignAuto         Align = C.YGAlignAuto
	AlignFlexStart    Align = C.YGAlignFlexStart
	AlignCenter       Align = C.YGAlignCenter
	AlignFlexEnd      Align = C.YGAlignFlexEnd
	AlignStretch      Align = C.YGAlignStretch
	AlignBaseline     Align = C.YGAlignBaseline
	AlignSpaceBetween Align = C.YGAlignSpaceBetween
	AlignSpaceAround  Align = C.YGAlignSpaceAround
	AlignSpaceEvenly  Align = C.YGAlignSpaceEvenly
)

// BoxSizing controls how width and height are measured.
type BoxSizing int

const (
	BoxSizingBorderBox  BoxSizing = C.YGBoxSizingBorderBox
	BoxSizingContentBox BoxSizing = C.YGBoxSizingContentBox
)

// Dimension represents width or height.
type Dimension int

const (
	DimensionWidth  Dimension = C.YGDimensionWidth
	DimensionHeight Dimension = C.YGDimensionHeight
)

// Direction represents text direction.
type Direction int

const (
	DirectionInherit Direction = C.YGDirectionInherit
	DirectionLTR     Direction = C.YGDirectionLTR
	DirectionRTL     Direction = C.YGDirectionRTL
)

// Display controls whether a node is displayed.
type Display int

const (
	DisplayFlex     Display = C.YGDisplayFlex
	DisplayNone     Display = C.YGDisplayNone
	DisplayContents Display = C.YGDisplayContents
)

// Edge represents an edge for margin, padding, or border.
type Edge int

const (
	EdgeLeft       Edge = C.YGEdgeLeft
	EdgeTop        Edge = C.YGEdgeTop
	EdgeRight      Edge = C.YGEdgeRight
	EdgeBottom     Edge = C.YGEdgeBottom
	EdgeStart      Edge = C.YGEdgeStart
	EdgeEnd        Edge = C.YGEdgeEnd
	EdgeHorizontal Edge = C.YGEdgeHorizontal
	EdgeVertical   Edge = C.YGEdgeVertical
	EdgeAll        Edge = C.YGEdgeAll
)

// Errata controls Yoga compatibility settings.
type Errata int

const (
	ErrataNone                                         Errata = C.YGErrataNone
	ErrataStretchFlexBasis                             Errata = C.YGErrataStretchFlexBasis
	ErrataAbsolutePositionWithoutInsetsExcludesPadding Errata = C.YGErrataAbsolutePositionWithoutInsetsExcludesPadding
	ErrataAbsolutePercentAgainstInnerSize              Errata = C.YGErrataAbsolutePercentAgainstInnerSize
	ErrataAll                                          Errata = C.YGErrataAll
	ErrataClassic                                      Errata = C.YGErrataClassic
)

// ExperimentalFeature represents experimental Yoga features.
type ExperimentalFeature int

const (
	ExperimentalFeatureWebFlexBasis ExperimentalFeature = C.YGExperimentalFeatureWebFlexBasis
)

// FlexDirection controls the direction of flex items.
type FlexDirection int

const (
	FlexDirectionColumn        FlexDirection = C.YGFlexDirectionColumn
	FlexDirectionColumnReverse FlexDirection = C.YGFlexDirectionColumnReverse
	FlexDirectionRow           FlexDirection = C.YGFlexDirectionRow
	FlexDirectionRowReverse    FlexDirection = C.YGFlexDirectionRowReverse
)

// Gutter represents gap types.
type Gutter int

const (
	GutterColumn Gutter = C.YGGutterColumn
	GutterRow    Gutter = C.YGGutterRow
	GutterAll    Gutter = C.YGGutterAll
)

// Justify controls alignment along the main axis.
type Justify int

const (
	JustifyFlexStart    Justify = C.YGJustifyFlexStart
	JustifyCenter       Justify = C.YGJustifyCenter
	JustifyFlexEnd      Justify = C.YGJustifyFlexEnd
	JustifySpaceBetween Justify = C.YGJustifySpaceBetween
	JustifySpaceAround  Justify = C.YGJustifySpaceAround
	JustifySpaceEvenly  Justify = C.YGJustifySpaceEvenly
)

// LogLevel represents logging verbosity.
type LogLevel int

const (
	LogLevelError   LogLevel = C.YGLogLevelError
	LogLevelWarn    LogLevel = C.YGLogLevelWarn
	LogLevelInfo    LogLevel = C.YGLogLevelInfo
	LogLevelDebug   LogLevel = C.YGLogLevelDebug
	LogLevelVerbose LogLevel = C.YGLogLevelVerbose
	LogLevelFatal   LogLevel = C.YGLogLevelFatal
)

// MeasureMode represents how a node should be measured.
type MeasureMode int

const (
	MeasureModeUndefined MeasureMode = C.YGMeasureModeUndefined
	MeasureModeExactly   MeasureMode = C.YGMeasureModeExactly
	MeasureModeAtMost    MeasureMode = C.YGMeasureModeAtMost
)

// NodeType distinguishes between default and text nodes.
type NodeType int

const (
	NodeTypeDefault NodeType = C.YGNodeTypeDefault
	NodeTypeText    NodeType = C.YGNodeTypeText
)

// Overflow controls how overflowing content is handled.
type Overflow int

const (
	OverflowVisible Overflow = C.YGOverflowVisible
	OverflowHidden  Overflow = C.YGOverflowHidden
	OverflowScroll  Overflow = C.YGOverflowScroll
)

// PositionType controls how a node is positioned.
type PositionType int

const (
	PositionTypeStatic   PositionType = C.YGPositionTypeStatic
	PositionTypeRelative PositionType = C.YGPositionTypeRelative
	PositionTypeAbsolute PositionType = C.YGPositionTypeAbsolute
)

// Unit represents the unit of a value.
type Unit int

const (
	UnitUndefined  Unit = C.YGUnitUndefined
	UnitPoint      Unit = C.YGUnitPoint
	UnitPercent    Unit = C.YGUnitPercent
	UnitAuto       Unit = C.YGUnitAuto
	UnitMaxContent Unit = C.YGUnitMaxContent
	UnitFitContent Unit = C.YGUnitFitContent
	UnitStretch    Unit = C.YGUnitStretch
)

// Wrap controls whether items wrap to the next line.
type Wrap int

const (
	WrapNoWrap      Wrap = C.YGWrapNoWrap
	WrapWrap        Wrap = C.YGWrapWrap
	WrapWrapReverse Wrap = C.YGWrapWrapReverse
)

// String returns the string representation of Align.
func (a Align) String() string {
	return C.GoString(C.YGAlignToString(C.YGAlign(a)))
}

// String returns the string representation of BoxSizing.
func (b BoxSizing) String() string {
	return C.GoString(C.YGBoxSizingToString(C.YGBoxSizing(b)))
}

// String returns the string representation of Dimension.
func (d Dimension) String() string {
	return C.GoString(C.YGDimensionToString(C.YGDimension(d)))
}

// String returns the string representation of Direction.
func (d Direction) String() string {
	return C.GoString(C.YGDirectionToString(C.YGDirection(d)))
}

// String returns the string representation of Display.
func (d Display) String() string {
	return C.GoString(C.YGDisplayToString(C.YGDisplay(d)))
}

// String returns the string representation of Edge.
func (e Edge) String() string {
	return C.GoString(C.YGEdgeToString(C.YGEdge(e)))
}

// String returns the string representation of Errata.
func (e Errata) String() string {
	return C.GoString(C.YGErrataToString(C.YGErrata(e)))
}

// String returns the string representation of ExperimentalFeature.
func (e ExperimentalFeature) String() string {
	return C.GoString(C.YGExperimentalFeatureToString(C.YGExperimentalFeature(e)))
}

// String returns the string representation of FlexDirection.
func (f FlexDirection) String() string {
	return C.GoString(C.YGFlexDirectionToString(C.YGFlexDirection(f)))
}

// String returns the string representation of Gutter.
func (g Gutter) String() string {
	return C.GoString(C.YGGutterToString(C.YGGutter(g)))
}

// String returns the string representation of Justify.
func (j Justify) String() string {
	return C.GoString(C.YGJustifyToString(C.YGJustify(j)))
}

// String returns the string representation of LogLevel.
func (l LogLevel) String() string {
	return C.GoString(C.YGLogLevelToString(C.YGLogLevel(l)))
}

// String returns the string representation of MeasureMode.
func (m MeasureMode) String() string {
	return C.GoString(C.YGMeasureModeToString(C.YGMeasureMode(m)))
}

// String returns the string representation of NodeType.
func (n NodeType) String() string {
	return C.GoString(C.YGNodeTypeToString(C.YGNodeType(n)))
}

// String returns the string representation of Overflow.
func (o Overflow) String() string {
	return C.GoString(C.YGOverflowToString(C.YGOverflow(o)))
}

// String returns the string representation of PositionType.
func (p PositionType) String() string {
	return C.GoString(C.YGPositionTypeToString(C.YGPositionType(p)))
}

// String returns the string representation of Unit.
func (u Unit) String() string {
	return C.GoString(C.YGUnitToString(C.YGUnit(u)))
}

// String returns the string representation of Wrap.
func (w Wrap) String() string {
	return C.GoString(C.YGWrapToString(C.YGWrap(w)))
}
