// Package yoga provides Go bindings to the Yoga C++ flexbox layout engine using CGO.
// Yoga is an embeddable layout engine that implements Flexbox, developed by Meta.
//
// Basic usage:
//
//	root := yoga.NewNode()
//	root.SetWidth(100)
//	root.SetHeight(100)
//
//	child := yoga.NewNode()
//	child.SetFlexGrow(1)
//	root.InsertChild(child, 0)
//
//	root.CalculateLayout(yoga.Undefined, yoga.Undefined, yoga.DirectionLTR)
//
//	fmt.Printf("Child: left=%.1f, top=%.1f, width=%.1f, height=%.1f\n",
//	    child.LayoutLeft(), child.LayoutTop(),
//	    child.LayoutWidth(), child.LayoutHeight())
package yoga

// #cgo CFLAGS: -I${SRCDIR}/include
// #cgo CXXFLAGS: -I${SRCDIR}/include -std=c++20 -fexceptions -frtti -fno-omit-frame-pointer -O2 -Wall
// #cgo LDFLAGS: -L${SRCDIR}/lib -lyogacore -lstdc++ -lm
//
// #include <stdlib.h>
// #include <yoga/Yoga.h>
//
// // Helper to cast away const for functions that need non-const
// static inline YGConfigRef configFromConst(YGConfigConstRef c) {
//     return (YGConfigRef)c;
// }
//
// static inline YGNodeRef nodeFromConst(YGNodeConstRef n) {
//     return (YGNodeRef)n;
// }
import "C"
import "math"

// Undefined represents an undefined dimension value (NaN).
var Undefined = float32(math.NaN())

// Predefined value constants
var (
	// ValueAuto represents an auto dimension value
	ValueAuto = fromCValue(C.YGValueAuto)
	// ValueUndefined represents an undefined dimension value
	ValueUndefined = fromCValue(C.YGValueUndefined)
	// ValueZero represents a zero point dimension value
	ValueZero = fromCValue(C.YGValueZero)
)

// FloatIsUndefined returns true if the value is undefined (NaN).
func FloatIsUndefined(value float32) bool {
	return bool(C.YGFloatIsUndefined(C.float(value)))
}

// RoundValueToPixelGrid rounds a point value to the nearest whole pixel.
func RoundValueToPixelGrid(value float64, pointScaleFactor float64, forceCeil bool, forceFloor bool) float32 {
	return float32(C.YGRoundValueToPixelGrid(C.double(value), C.double(pointScaleFactor), C.bool(forceCeil), C.bool(forceFloor)))
}

// Size represents width and height dimensions.
type Size struct {
	Width  float32
	Height float32
}

// Value represents a style value with a unit.
type Value struct {
	Value float32
	Unit  Unit
}

// Point creates a point value.
func Point(v float32) Value {
	return Value{Value: v, Unit: UnitPoint}
}

// Percent creates a percent value.
func Percent(v float32) Value {
	return Value{Value: v, Unit: UnitPercent}
}

// Auto returns an auto value.
func Auto() Value {
	return Value{Unit: UnitAuto}
}

// IsUndefined returns true if the value is undefined.
func (v Value) IsUndefined() bool {
	return v.Unit == UnitUndefined
}

// IsAuto returns true if the value is auto.
func (v Value) IsAuto() bool {
	return v.Unit == UnitAuto
}

// toCValue converts to C.YGValue
func (v Value) toCValue() C.YGValue {
	return C.YGValue{value: C.float(v.Value), unit: C.YGUnit(v.Unit)}
}

// fromCValue converts from C.YGValue
func fromCValue(v C.YGValue) Value {
	return Value{Value: float32(v.value), Unit: Unit(v.unit)}
}

// fromCSize converts C.YGSize to Size
func fromCSize(s C.YGSize) Size {
	return Size{Width: float32(s.width), Height: float32(s.height)}
}

// toCSize converts Size to C.YGSize
func toCSize(s Size) C.YGSize {
	return C.YGSize{width: C.float(s.Width), height: C.float(s.Height)}
}
