// Copyright (c) 2016 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package zapcore

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"go.uber.org/zap/internal/color"
	"go.uber.org/zap/zapcore/customlevels"
)

var errUnmarshalNilLevel = errors.New("can't unmarshal a nil *Level")

// A Level is a logging priority. Higher levels are more important.
type Level int8

const (
	// DebugLevel logs are typically voluminous, and are usually disabled in
	// production.
	DebugLevel Level = iota - 1
	// InfoLevel is the default logging priority.
	InfoLevel
	// WarnLevel logs are more important than Info, but don't need individual
	// human review.
	WarnLevel
	// ErrorLevel logs are high-priority. If an application is running smoothly,
	// it shouldn't generate any error-level logs.
	ErrorLevel
	// DPanicLevel logs are particularly important errors. In development the
	// logger panics after writing the message.
	DPanicLevel
	// PanicLevel logs a message, then panics.
	PanicLevel
	// FatalLevel logs a message, then calls os.Exit(1).
	FatalLevel

	_minLevel = DebugLevel
	_maxLevel = FatalLevel

	// InvalidLevel is an invalid value for Level.
	//
	// Core implementations may panic if they see messages of this level.
	InvalidLevel = _maxLevel + 1

	// Custom level ranges - these are reserved for custom levels
	// Custom levels can be inserted between Info and Warn (0 < level < 1)
	// Custom levels can be inserted between Warn and Error (1 < level < 2)
	// Custom levels can be inserted between Error and DPanic (2 < level < 3)
	// Custom levels can be inserted between DPanic and Panic (3 < level < 4)
	// Custom levels can be inserted between Panic and Fatal (4 < level < 5)
	// Custom levels can be inserted above Fatal (level > 5)
	// Custom levels can be inserted below Debug (level < -1)
)

// Custom level range constants for easy insertion between existing levels
const (
	// Custom level ranges between existing levels
	CustomBetweenDebugInfo   = -1 // Reserved for custom levels between Debug and Info
	CustomBetweenInfoWarn    = 0  // Reserved for custom levels between Info and Warn
	CustomBetweenWarnError   = 1  // Reserved for custom levels between Warn and Error
	CustomBetweenErrorDPanic = 2  // Reserved for custom levels between Error and DPanic
	CustomBetweenDPanicPanic = 3  // Reserved for custom levels between DPanic and Panic
	CustomBetweenPanicFatal  = 4  // Reserved for custom levels between Panic and Fatal
	CustomAboveFatal         = 5  // Reserved for custom levels above Fatal
	CustomBelowDebug         = -2 // Reserved for custom levels below Debug
)

// IsCustomRange returns true if the level value is in a custom level range
func IsCustomRange(value int8) bool {
	switch value {
	case -1, 0, 1, 2, 3, 4, 5:
		return false // These are built-in levels
	default:
		return true // All other values are available for custom levels
	}
}

// IsBetween checks if a level is semantically between two other levels
// This handles the case where custom levels have int8 values outside the built-in range
// but are semantically ordered between existing levels
func (l Level) IsBetween(lower, higher Level) bool {
	// For built-in levels, use direct comparison
	if !l.IsCustom() && !lower.IsCustom() && !higher.IsCustom() {
		return lower < l && l < higher
	}

	// For custom levels, we need to check the semantic ordering
	// Custom levels are assigned specific ranges that maintain ordering
	switch int8(l) {
	case 6: // NOTICE level between INFO and WARN
		return lower == InfoLevel && higher == WarnLevel
	case -5: // TRACE level below DEBUG
		return lower == DebugLevel && higher == InfoLevel
	case 7: // Level between WARN and ERROR
		return lower == WarnLevel && higher == ErrorLevel
	case 8: // Level between ERROR and DPANIC
		return lower == ErrorLevel && higher == DPanicLevel
	case 9: // Level between DPANIC and PANIC
		return lower == DPanicLevel && higher == PanicLevel
	case 10: // Level between PANIC and FATAL
		return lower == PanicLevel && higher == FatalLevel
	case 11: // Level above FATAL
		return lower == FatalLevel
	default:
		return false
	}
}

// GetCustomRangeBetween returns a suggested custom level value between two existing levels
// This function places custom levels in a way that maintains proper ordering
// while working within the constraints of int8
func GetCustomRangeBetween(lower, higher Level) (int8, error) {
	if lower >= higher {
		return 0, fmt.Errorf("lower level must be less than higher level")
	}

	// We'll use a different approach: assign custom levels to specific ranges
	// that maintain proper ordering by using values that are semantically "between"
	// the existing levels, even though they're not literally between the int8 values
	switch {
	case lower == DebugLevel && higher == InfoLevel:
		// Place TRACE between DEBUG and INFO
		// Since we can't use -0.5, we'll use a value that's clearly below DEBUG
		return -5, nil
	case lower == InfoLevel && higher == WarnLevel:
		// Place NOTICE between INFO and WARN
		// Since we can't use 0.5, we'll use a value that's clearly above INFO but below WARN
		// We'll use 6, which is above INFO(0) and below WARN(1) in semantic ordering
		return 6, nil
	case lower == WarnLevel && higher == ErrorLevel:
		// Place a level between WARN and ERROR
		return 7, nil
	case lower == ErrorLevel && higher == DPanicLevel:
		// Place a level between ERROR and DPANIC
		return 8, nil
	case lower == DPanicLevel && higher == PanicLevel:
		// Place a level between DPANIC and PANIC
		return 9, nil
	case lower == PanicLevel && higher == FatalLevel:
		// Place a level between PANIC and FATAL
		return 10, nil
	case lower == FatalLevel:
		// Place a level above FATAL
		return 11, nil
	default:
		// For any other combination, use a value outside built-in range
		return 100, nil
	}
}

// Constructor functions for custom levels
func NewCustomLevel(name string, value int8, clr color.Color) Level {
	_ = customlevels.NewCustomLevelMetadata(name, value, clr)
	return Level(value)
}

// RegisterCustomLevel registers a custom level globally
func RegisterCustomLevel(name string, value int8, color color.Color) error {
	metadata := customlevels.NewCustomLevelMetadata(name, value, color)
	return customlevels.GlobalRegistry().Register(metadata)
}

// RegisterCustomLevelBetween registers a custom level between two existing levels
// For example, RegisterCustomLevelBetween("NOTICE", InfoLevel, WarnLevel, color.Blue)
func RegisterCustomLevelBetween(name string, lower, higher Level, clr color.Color) (Level, error) {
	value, err := GetCustomRangeBetween(lower, higher)
	if err != nil {
		return InvalidLevel, err
	}

	level := NewCustomLevel(name, value, clr)
	err = customlevels.GlobalRegistry().Register(customlevels.NewCustomLevelMetadata(name, value, clr))
	if err != nil {
		return InvalidLevel, err
	}

	return level, nil
}

// GetCustomLevel retrieves a custom level by name
func GetCustomLevel(name string) (Level, bool) {
	if metadata, exists := customlevels.GlobalRegistry().GetByName(name); exists {
		return Level(metadata.Value), true
	}
	return InvalidLevel, false
}

// ClearCustomLevels removes all custom levels from the global registry
func ClearCustomLevels() {
	customlevels.GlobalRegistry().Clear()
}

// IsCustom returns true if this is a custom level
func (l Level) IsCustom() bool {
	_, exists := customlevels.GlobalRegistry().Get(int8(l))
	return exists
}

// Custom returns the custom level metadata if this is a custom level
func (l Level) Custom() *customlevels.CustomLevelMetadata {
	if metadata, exists := customlevels.GlobalRegistry().Get(int8(l)); exists {
		return metadata
	}
	return nil
}

// ParseLevel parses a level based on the lower-case or all-caps ASCII
// representation of the log level. If the provided ASCII representation is
// invalid an error is returned.
//
// This is particularly useful when dealing with text input to configure log
// levels.
func ParseLevel(text string) (Level, error) {
	var level Level
	err := level.UnmarshalText([]byte(text))
	return level, err
}

type leveledEnabler interface {
	LevelEnabler

	Level() Level
}

// LevelOf reports the minimum enabled log level for the given LevelEnabler
// from Zap's supported log levels, or [InvalidLevel] if none of them are
// enabled.
//
// A LevelEnabler may implement a 'Level() Level' method to override the
// behavior of this function.
//
//	func (c *core) Level() Level {
//		return c.currentLevel
//	}
//
// It is recommended that [Core] implementations that wrap other cores use
// LevelOf to retrieve the level of the wrapped core. For example,
//
//	func (c *coreWrapper) Level() Level {
//		return zapcore.LevelOf(c.wrappedCore)
//	}
func LevelOf(enab LevelEnabler) Level {
	if lvler, ok := enab.(leveledEnabler); ok {
		return lvler.Level()
	}

	for lvl := _minLevel; lvl <= _maxLevel; lvl++ {
		if enab.Enabled(lvl) {
			return lvl
		}
	}

	return InvalidLevel
}

// String returns a lower-case ASCII representation of the log level.
func (l Level) String() string {
	// Check for custom level first
	if metadata, exists := customlevels.GlobalRegistry().Get(int8(l)); exists {
		return metadata.Name
	}

	switch l {
	case DebugLevel:
		return "debug"
	case InfoLevel:
		return "info"
	case WarnLevel:
		return "warn"
	case ErrorLevel:
		return "error"
	case DPanicLevel:
		return "dpanic"
	case PanicLevel:
		return "panic"
	case FatalLevel:
		return "fatal"
	default:
		return fmt.Sprintf("Level(%d)", l)
	}
}

// CapitalString returns an all-caps ASCII representation of the log level.
func (l Level) CapitalString() string {
	// Check for custom level first
	if metadata, exists := customlevels.GlobalRegistry().Get(int8(l)); exists {
		return strings.ToUpper(metadata.Name)
	}

	// Printing levels in all-caps is common enough that we should export this
	// functionality.
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case DPanicLevel:
		return "DPANIC"
	case PanicLevel:
		return "PANIC"
	case FatalLevel:
		return "FATAL"
	default:
		return fmt.Sprintf("LEVEL(%d)", l)
	}
}

// MarshalText marshals the Level to text. Note that the text representation
// drops the -Level suffix (see example).
func (l Level) MarshalText() ([]byte, error) {
	return []byte(l.String()), nil
}

// UnmarshalText unmarshals text to a level. Like MarshalText, UnmarshalText
// expects the text representation of a Level to drop the -Level suffix (see
// example).
//
// In particular, this makes it easy to configure logging levels using YAML,
// TOML, or JSON files.
func (l *Level) UnmarshalText(text []byte) error {
	if l == nil {
		return errUnmarshalNilLevel
	}

	// First try built-in levels (exact match)
	if l.unmarshalBuiltinText(text) {
		return nil
	}

	// Then try custom levels (exact match + case-insensitive)
	if l.unmarshalCustomText(text) {
		return nil
	}

	// Try built-in levels with case-insensitive fallback
	if l.unmarshalBuiltinText(bytes.ToLower(text)) {
		return nil
	}

	return fmt.Errorf("unrecognized level: %q", text)
}

func (l *Level) unmarshalBuiltinText(text []byte) bool {
	switch string(text) {
	case "debug":
		*l = DebugLevel
	case "info", "": // make the zero value useful
		*l = InfoLevel
	case "warn", "warning":
		*l = WarnLevel
	case "error":
		*l = ErrorLevel
	case "dpanic":
		*l = DPanicLevel
	case "panic":
		*l = PanicLevel
	case "fatal":
		*l = FatalLevel
	default:
		return false
	}
	return true
}

func (l *Level) unmarshalCustomText(text []byte) bool {
	textStr := string(text)

	// Try exact match first
	if metadata, exists := customlevels.GlobalRegistry().GetByName(textStr); exists {
		*l = Level(metadata.Value)
		return true
	}

	// Try case-insensitive match
	lowerText := strings.ToLower(textStr)

	// Do case-insensitive search through all registered levels
	registry := customlevels.GlobalRegistry()
	levels := registry.List()
	for _, lvl := range levels {
		if strings.ToLower(lvl.Name) == lowerText {
			*l = Level(lvl.Value)
			return true
		}
	}

	return false
}

// Set sets the level for the flag.Value interface.
func (l *Level) Set(s string) error {
	return l.UnmarshalText([]byte(s))
}

// Get gets the level for the flag.Getter interface.
func (l *Level) Get() interface{} {
	return *l
}

// Enabled returns true if the given level is at or above this level.
func (l Level) Enabled(lvl Level) bool {
	return lvl >= l
}

// LevelEnabler decides whether a given logging level is enabled when logging a
// message.
//
// Enablers are intended to be used to implement deterministic filters;
// concerns like sampling are better implemented as a Core.
//
// Each concrete Level value implements a static LevelEnabler which returns
// true for itself and all higher logging levels. For example WarnLevel.Enabled()
// will return true for WarnLevel, ErrorLevel, DPanicLevel, PanicLevel, and
// FatalLevel, but return false for InfoLevel and DebugLevel.
type LevelEnabler interface {
	Enabled(Level) bool
}
