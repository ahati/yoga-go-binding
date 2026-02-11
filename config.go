package yoga

// #include <yoga/Yoga.h>
import "C"
import (
	"runtime"
	"unsafe"
)

// Config represents a Yoga configuration.
type Config struct {
	config C.YGConfigRef
}

// NewConfig creates a new Yoga configuration.
func NewConfig() *Config {
	c := &Config{config: C.YGConfigNew()}
	runtime.SetFinalizer(c, (*Config).Free)
	return c
}

// DefaultConfig returns the default Yoga configuration.
func DefaultConfig() *Config {
	return &Config{config: C.YGConfigRef(C.YGConfigGetDefault())}
}

// Free releases the configuration.
// Note: Do not free the default config.
func (c *Config) Free() {
	if c.config != nil {
		C.YGConfigFree(c.config)
		c.config = nil
	}
}

// SetUseWebDefaults sets whether to use web-compatible defaults.
func (c *Config) SetUseWebDefaults(enabled bool) {
	C.YGConfigSetUseWebDefaults(c.config, C.bool(enabled))
}

// UseWebDefaults returns whether web defaults are enabled.
func (c *Config) UseWebDefaults() bool {
	return bool(C.YGConfigGetUseWebDefaults(c.config))
}

// SetPointScaleFactor sets the scale factor for layout rounding.
func (c *Config) SetPointScaleFactor(pixelsInPoint float32) {
	C.YGConfigSetPointScaleFactor(c.config, C.float(pixelsInPoint))
}

// PointScaleFactor returns the current point scale factor.
func (c *Config) PointScaleFactor() float32 {
	return float32(C.YGConfigGetPointScaleFactor(c.config))
}

// SetErrata sets the errata mode for compatibility.
func (c *Config) SetErrata(errata Errata) {
	C.YGConfigSetErrata(c.config, C.YGErrata(errata))
}

// Errata returns the current errata setting.
func (c *Config) Errata() Errata {
	return Errata(C.YGConfigGetErrata(c.config))
}

// SetExperimentalFeatureEnabled enables or disables an experimental feature.
func (c *Config) SetExperimentalFeatureEnabled(feature ExperimentalFeature, enabled bool) {
	C.YGConfigSetExperimentalFeatureEnabled(c.config, C.YGExperimentalFeature(feature), C.bool(enabled))
}

// IsExperimentalFeatureEnabled returns whether an experimental feature is enabled.
func (c *Config) IsExperimentalFeatureEnabled(feature ExperimentalFeature) bool {
	return bool(C.YGConfigIsExperimentalFeatureEnabled(c.config, C.YGExperimentalFeature(feature)))
}

// SetContext sets an arbitrary context pointer on the config.
func (c *Config) SetContext(context unsafe.Pointer) {
	C.YGConfigSetContext(c.config, context)
}

// Context returns the context pointer set on the config.
func (c *Config) Context() unsafe.Pointer {
	return C.YGConfigGetContext(c.config)
}
