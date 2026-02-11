package yoga

// #include <yoga/Yoga.h>
import "C"

// Style methods for Node

// CopyStyle copies all style properties from another node.
func (n *Node) CopyStyle(src *Node) {
	C.YGNodeCopyStyle(n.node, src.node)
}

// SetDirection sets the direction property.
func (n *Node) SetDirection(direction Direction) {
	C.YGNodeStyleSetDirection(n.node, C.YGDirection(direction))
}

// Direction returns the direction property.
func (n *Node) Direction() Direction {
	return Direction(C.YGNodeStyleGetDirection(n.node))
}

// SetFlexDirection sets the flex direction property.
func (n *Node) SetFlexDirection(flexDirection FlexDirection) {
	C.YGNodeStyleSetFlexDirection(n.node, C.YGFlexDirection(flexDirection))
}

// FlexDirection returns the flex direction property.
func (n *Node) FlexDirection() FlexDirection {
	return FlexDirection(C.YGNodeStyleGetFlexDirection(n.node))
}

// SetJustifyContent sets the justify content property.
func (n *Node) SetJustifyContent(justify Justify) {
	C.YGNodeStyleSetJustifyContent(n.node, C.YGJustify(justify))
}

// JustifyContent returns the justify content property.
func (n *Node) JustifyContent() Justify {
	return Justify(C.YGNodeStyleGetJustifyContent(n.node))
}

// SetAlignContent sets the align content property.
func (n *Node) SetAlignContent(align Align) {
	C.YGNodeStyleSetAlignContent(n.node, C.YGAlign(align))
}

// AlignContent returns the align content property.
func (n *Node) AlignContent() Align {
	return Align(C.YGNodeStyleGetAlignContent(n.node))
}

// SetAlignItems sets the align items property.
func (n *Node) SetAlignItems(align Align) {
	C.YGNodeStyleSetAlignItems(n.node, C.YGAlign(align))
}

// AlignItems returns the align items property.
func (n *Node) AlignItems() Align {
	return Align(C.YGNodeStyleGetAlignItems(n.node))
}

// SetAlignSelf sets the align self property.
func (n *Node) SetAlignSelf(align Align) {
	C.YGNodeStyleSetAlignSelf(n.node, C.YGAlign(align))
}

// AlignSelf returns the align self property.
func (n *Node) AlignSelf() Align {
	return Align(C.YGNodeStyleGetAlignSelf(n.node))
}

// SetPositionType sets the position type property.
func (n *Node) SetPositionType(positionType PositionType) {
	C.YGNodeStyleSetPositionType(n.node, C.YGPositionType(positionType))
}

// PositionType returns the position type property.
func (n *Node) PositionType() PositionType {
	return PositionType(C.YGNodeStyleGetPositionType(n.node))
}

// SetFlexWrap sets the flex wrap property.
func (n *Node) SetFlexWrap(flexWrap Wrap) {
	C.YGNodeStyleSetFlexWrap(n.node, C.YGWrap(flexWrap))
}

// FlexWrap returns the flex wrap property.
func (n *Node) FlexWrap() Wrap {
	return Wrap(C.YGNodeStyleGetFlexWrap(n.node))
}

// SetOverflow sets the overflow property.
func (n *Node) SetOverflow(overflow Overflow) {
	C.YGNodeStyleSetOverflow(n.node, C.YGOverflow(overflow))
}

// Overflow returns the overflow property.
func (n *Node) Overflow() Overflow {
	return Overflow(C.YGNodeStyleGetOverflow(n.node))
}

// SetDisplay sets the display property.
func (n *Node) SetDisplay(display Display) {
	C.YGNodeStyleSetDisplay(n.node, C.YGDisplay(display))
}

// Display returns the display property.
func (n *Node) Display() Display {
	return Display(C.YGNodeStyleGetDisplay(n.node))
}

// SetFlex sets the flex property.
func (n *Node) SetFlex(flex float32) {
	C.YGNodeStyleSetFlex(n.node, C.float(flex))
}

// Flex returns the flex property.
func (n *Node) Flex() float32 {
	return float32(C.YGNodeStyleGetFlex(n.node))
}

// SetFlexGrow sets the flex grow property.
func (n *Node) SetFlexGrow(flexGrow float32) {
	C.YGNodeStyleSetFlexGrow(n.node, C.float(flexGrow))
}

// FlexGrow returns the flex grow property.
func (n *Node) FlexGrow() float32 {
	return float32(C.YGNodeStyleGetFlexGrow(n.node))
}

// SetFlexShrink sets the flex shrink property.
func (n *Node) SetFlexShrink(flexShrink float32) {
	C.YGNodeStyleSetFlexShrink(n.node, C.float(flexShrink))
}

// FlexShrink returns the flex shrink property.
func (n *Node) FlexShrink() float32 {
	return float32(C.YGNodeStyleGetFlexShrink(n.node))
}

// SetFlexBasis sets the flex basis property.
func (n *Node) SetFlexBasis(flexBasis float32) {
	C.YGNodeStyleSetFlexBasis(n.node, C.float(flexBasis))
}

// SetFlexBasisPercent sets the flex basis property as a percent.
func (n *Node) SetFlexBasisPercent(flexBasis float32) {
	C.YGNodeStyleSetFlexBasisPercent(n.node, C.float(flexBasis))
}

// SetFlexBasisAuto sets the flex basis property to auto.
func (n *Node) SetFlexBasisAuto() {
	C.YGNodeStyleSetFlexBasisAuto(n.node)
}

// SetFlexBasisMaxContent sets the flex basis property to max-content.
func (n *Node) SetFlexBasisMaxContent() {
	C.YGNodeStyleSetFlexBasisMaxContent(n.node)
}

// SetFlexBasisFitContent sets the flex basis property to fit-content.
func (n *Node) SetFlexBasisFitContent() {
	C.YGNodeStyleSetFlexBasisFitContent(n.node)
}

// SetFlexBasisStretch sets the flex basis property to stretch.
func (n *Node) SetFlexBasisStretch() {
	C.YGNodeStyleSetFlexBasisStretch(n.node)
}

// FlexBasis returns the flex basis property.
func (n *Node) FlexBasis() Value {
	return fromCValue(C.YGNodeStyleGetFlexBasis(n.node))
}

// SetPosition sets the position property for an edge.
func (n *Node) SetPosition(edge Edge, position float32) {
	C.YGNodeStyleSetPosition(n.node, C.YGEdge(edge), C.float(position))
}

// SetPositionPercent sets the position property for an edge as a percent.
func (n *Node) SetPositionPercent(edge Edge, position float32) {
	C.YGNodeStyleSetPositionPercent(n.node, C.YGEdge(edge), C.float(position))
}

// SetPositionAuto sets the position property for an edge to auto.
func (n *Node) SetPositionAuto(edge Edge) {
	C.YGNodeStyleSetPositionAuto(n.node, C.YGEdge(edge))
}

// Position returns the position property for an edge.
func (n *Node) Position(edge Edge) Value {
	return fromCValue(C.YGNodeStyleGetPosition(n.node, C.YGEdge(edge)))
}

// SetMargin sets the margin property for an edge.
func (n *Node) SetMargin(edge Edge, margin float32) {
	C.YGNodeStyleSetMargin(n.node, C.YGEdge(edge), C.float(margin))
}

// SetMarginPercent sets the margin property for an edge as a percent.
func (n *Node) SetMarginPercent(edge Edge, margin float32) {
	C.YGNodeStyleSetMarginPercent(n.node, C.YGEdge(edge), C.float(margin))
}

// SetMarginAuto sets the margin property for an edge to auto.
func (n *Node) SetMarginAuto(edge Edge) {
	C.YGNodeStyleSetMarginAuto(n.node, C.YGEdge(edge))
}

// Margin returns the margin property for an edge.
func (n *Node) Margin(edge Edge) Value {
	return fromCValue(C.YGNodeStyleGetMargin(n.node, C.YGEdge(edge)))
}

// SetPadding sets the padding property for an edge.
func (n *Node) SetPadding(edge Edge, padding float32) {
	C.YGNodeStyleSetPadding(n.node, C.YGEdge(edge), C.float(padding))
}

// SetPaddingPercent sets the padding property for an edge as a percent.
func (n *Node) SetPaddingPercent(edge Edge, padding float32) {
	C.YGNodeStyleSetPaddingPercent(n.node, C.YGEdge(edge), C.float(padding))
}

// Padding returns the padding property for an edge.
func (n *Node) Padding(edge Edge) Value {
	return fromCValue(C.YGNodeStyleGetPadding(n.node, C.YGEdge(edge)))
}

// SetBorder sets the border property for an edge.
func (n *Node) SetBorder(edge Edge, border float32) {
	C.YGNodeStyleSetBorder(n.node, C.YGEdge(edge), C.float(border))
}

// Border returns the border property for an edge.
func (n *Node) Border(edge Edge) float32 {
	return float32(C.YGNodeStyleGetBorder(n.node, C.YGEdge(edge)))
}

// SetGap sets the gap property for a gutter.
func (n *Node) SetGap(gutter Gutter, gapLength float32) {
	C.YGNodeStyleSetGap(n.node, C.YGGutter(gutter), C.float(gapLength))
}

// SetGapPercent sets the gap property for a gutter as a percent.
func (n *Node) SetGapPercent(gutter Gutter, gapLength float32) {
	C.YGNodeStyleSetGapPercent(n.node, C.YGGutter(gutter), C.float(gapLength))
}

// Gap returns the gap property for a gutter.
func (n *Node) Gap(gutter Gutter) Value {
	return fromCValue(C.YGNodeStyleGetGap(n.node, C.YGGutter(gutter)))
}

// SetBoxSizing sets the box sizing property.
func (n *Node) SetBoxSizing(boxSizing BoxSizing) {
	C.YGNodeStyleSetBoxSizing(n.node, C.YGBoxSizing(boxSizing))
}

// BoxSizing returns the box sizing property.
func (n *Node) BoxSizing() BoxSizing {
	return BoxSizing(C.YGNodeStyleGetBoxSizing(n.node))
}

// SetWidth sets the width property.
func (n *Node) SetWidth(width float32) {
	C.YGNodeStyleSetWidth(n.node, C.float(width))
}

// SetWidthPercent sets the width property as a percent.
func (n *Node) SetWidthPercent(width float32) {
	C.YGNodeStyleSetWidthPercent(n.node, C.float(width))
}

// SetWidthAuto sets the width property to auto.
func (n *Node) SetWidthAuto() {
	C.YGNodeStyleSetWidthAuto(n.node)
}

// SetWidthMaxContent sets the width property to max-content.
func (n *Node) SetWidthMaxContent() {
	C.YGNodeStyleSetWidthMaxContent(n.node)
}

// SetWidthFitContent sets the width property to fit-content.
func (n *Node) SetWidthFitContent() {
	C.YGNodeStyleSetWidthFitContent(n.node)
}

// SetWidthStretch sets the width property to stretch.
func (n *Node) SetWidthStretch() {
	C.YGNodeStyleSetWidthStretch(n.node)
}

// Width returns the width property.
func (n *Node) Width() Value {
	return fromCValue(C.YGNodeStyleGetWidth(n.node))
}

// SetHeight sets the height property.
func (n *Node) SetHeight(height float32) {
	C.YGNodeStyleSetHeight(n.node, C.float(height))
}

// SetHeightPercent sets the height property as a percent.
func (n *Node) SetHeightPercent(height float32) {
	C.YGNodeStyleSetHeightPercent(n.node, C.float(height))
}

// SetHeightAuto sets the height property to auto.
func (n *Node) SetHeightAuto() {
	C.YGNodeStyleSetHeightAuto(n.node)
}

// SetHeightMaxContent sets the height property to max-content.
func (n *Node) SetHeightMaxContent() {
	C.YGNodeStyleSetHeightMaxContent(n.node)
}

// SetHeightFitContent sets the height property to fit-content.
func (n *Node) SetHeightFitContent() {
	C.YGNodeStyleSetHeightFitContent(n.node)
}

// SetHeightStretch sets the height property to stretch.
func (n *Node) SetHeightStretch() {
	C.YGNodeStyleSetHeightStretch(n.node)
}

// Height returns the height property.
func (n *Node) Height() Value {
	return fromCValue(C.YGNodeStyleGetHeight(n.node))
}

// SetMinWidth sets the min width property.
func (n *Node) SetMinWidth(minWidth float32) {
	C.YGNodeStyleSetMinWidth(n.node, C.float(minWidth))
}

// SetMinWidthPercent sets the min width property as a percent.
func (n *Node) SetMinWidthPercent(minWidth float32) {
	C.YGNodeStyleSetMinWidthPercent(n.node, C.float(minWidth))
}

// SetMinWidthMaxContent sets the min width property to max-content.
func (n *Node) SetMinWidthMaxContent() {
	C.YGNodeStyleSetMinWidthMaxContent(n.node)
}

// SetMinWidthFitContent sets the min width property to fit-content.
func (n *Node) SetMinWidthFitContent() {
	C.YGNodeStyleSetMinWidthFitContent(n.node)
}

// SetMinWidthStretch sets the min width property to stretch.
func (n *Node) SetMinWidthStretch() {
	C.YGNodeStyleSetMinWidthStretch(n.node)
}

// MinWidth returns the min width property.
func (n *Node) MinWidth() Value {
	return fromCValue(C.YGNodeStyleGetMinWidth(n.node))
}

// SetMinHeight sets the min height property.
func (n *Node) SetMinHeight(minHeight float32) {
	C.YGNodeStyleSetMinHeight(n.node, C.float(minHeight))
}

// SetMinHeightPercent sets the min height property as a percent.
func (n *Node) SetMinHeightPercent(minHeight float32) {
	C.YGNodeStyleSetMinHeightPercent(n.node, C.float(minHeight))
}

// SetMinHeightMaxContent sets the min height property to max-content.
func (n *Node) SetMinHeightMaxContent() {
	C.YGNodeStyleSetMinHeightMaxContent(n.node)
}

// SetMinHeightFitContent sets the min height property to fit-content.
func (n *Node) SetMinHeightFitContent() {
	C.YGNodeStyleSetMinHeightFitContent(n.node)
}

// SetMinHeightStretch sets the min height property to stretch.
func (n *Node) SetMinHeightStretch() {
	C.YGNodeStyleSetMinHeightStretch(n.node)
}

// MinHeight returns the min height property.
func (n *Node) MinHeight() Value {
	return fromCValue(C.YGNodeStyleGetMinHeight(n.node))
}

// SetMaxWidth sets the max width property.
func (n *Node) SetMaxWidth(maxWidth float32) {
	C.YGNodeStyleSetMaxWidth(n.node, C.float(maxWidth))
}

// SetMaxWidthPercent sets the max width property as a percent.
func (n *Node) SetMaxWidthPercent(maxWidth float32) {
	C.YGNodeStyleSetMaxWidthPercent(n.node, C.float(maxWidth))
}

// SetMaxWidthMaxContent sets the max width property to max-content.
func (n *Node) SetMaxWidthMaxContent() {
	C.YGNodeStyleSetMaxWidthMaxContent(n.node)
}

// SetMaxWidthFitContent sets the max width property to fit-content.
func (n *Node) SetMaxWidthFitContent() {
	C.YGNodeStyleSetMaxWidthFitContent(n.node)
}

// SetMaxWidthStretch sets the max width property to stretch.
func (n *Node) SetMaxWidthStretch() {
	C.YGNodeStyleSetMaxWidthStretch(n.node)
}

// MaxWidth returns the max width property.
func (n *Node) MaxWidth() Value {
	return fromCValue(C.YGNodeStyleGetMaxWidth(n.node))
}

// SetMaxHeight sets the max height property.
func (n *Node) SetMaxHeight(maxHeight float32) {
	C.YGNodeStyleSetMaxHeight(n.node, C.float(maxHeight))
}

// SetMaxHeightPercent sets the max height property as a percent.
func (n *Node) SetMaxHeightPercent(maxHeight float32) {
	C.YGNodeStyleSetMaxHeightPercent(n.node, C.float(maxHeight))
}

// SetMaxHeightMaxContent sets the max height property to max-content.
func (n *Node) SetMaxHeightMaxContent() {
	C.YGNodeStyleSetMaxHeightMaxContent(n.node)
}

// SetMaxHeightFitContent sets the max height property to fit-content.
func (n *Node) SetMaxHeightFitContent() {
	C.YGNodeStyleSetMaxHeightFitContent(n.node)
}

// SetMaxHeightStretch sets the max height property to stretch.
func (n *Node) SetMaxHeightStretch() {
	C.YGNodeStyleSetMaxHeightStretch(n.node)
}

// MaxHeight returns the max height property.
func (n *Node) MaxHeight() Value {
	return fromCValue(C.YGNodeStyleGetMaxHeight(n.node))
}

// SetAspectRatio sets the aspect ratio property.
func (n *Node) SetAspectRatio(aspectRatio float32) {
	C.YGNodeStyleSetAspectRatio(n.node, C.float(aspectRatio))
}

// AspectRatio returns the aspect ratio property.
func (n *Node) AspectRatio() float32 {
	return float32(C.YGNodeStyleGetAspectRatio(n.node))
}
