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

package customlevels

import (
	"go.uber.org/zap/internal/color"
)

// CustomLevelMetadata represents metadata for a custom log level
type CustomLevelMetadata struct {
	Name     string                 // Level name (e.g., "NOTICE", "TRACE")
	Value    int8                   // Numeric value for comparison
	Color    color.Color            // Display color
	Priority int                    // Ordering priority (lower = higher priority)
	metadata map[string]interface{} // Additional metadata
}

// NewCustomLevelMetadata creates new custom level metadata
func NewCustomLevelMetadata(name string, value int8, color color.Color) *CustomLevelMetadata {
	return &CustomLevelMetadata{
		Name:     name,
		Value:    value,
		Color:    color,
		Priority: int(value),
		metadata: make(map[string]interface{}),
	}
}

// SetMetadata sets additional metadata for the level
func (cl *CustomLevelMetadata) SetMetadata(key string, value interface{}) {
	cl.metadata[key] = value
}

// GetMetadata retrieves metadata for the level
func (cl *CustomLevelMetadata) GetMetadata(key string) (interface{}, bool) {
	value, exists := cl.metadata[key]
	return value, exists
}
