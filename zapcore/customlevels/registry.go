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
	"errors"
	"fmt"
	"sort"
	"sync"
)

// Registry manages custom log level metadata
type Registry struct {
	levels    map[int8]*CustomLevelMetadata
	names     map[string]int8
	callbacks []func(*CustomLevelMetadata)
	mu        sync.RWMutex
}

// Global registry instance
var globalRegistry *Registry
var once sync.Once

// NewRegistry creates a new custom level registry
func NewRegistry() *Registry {
	return &Registry{
		levels:    make(map[int8]*CustomLevelMetadata),
		names:     make(map[string]int8),
		callbacks: make([]func(*CustomLevelMetadata), 0),
	}
}

// GlobalRegistry returns the global registry instance
func GlobalRegistry() *Registry {
	once.Do(func() {
		globalRegistry = NewRegistry()
	})
	return globalRegistry
}

// Register adds a new custom level to the registry
func (r *Registry) Register(metadata *CustomLevelMetadata) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Validate metadata
	if err := r.validateMetadata(metadata); err != nil {
		return err
	}

	// Check for conflicts with built-in levels
	if err := r.checkBuiltinConflicts(metadata.Value); err != nil {
		return err
	}

	// Check for conflicts with existing custom levels
	if existing, exists := r.levels[metadata.Value]; exists {
		return fmt.Errorf("level value %d already registered with name '%s'",
			metadata.Value, existing.Name)
	}

	if existing, exists := r.names[metadata.Name]; exists {
		return fmt.Errorf("level name '%s' already registered with value %d",
			metadata.Name, existing)
	}

	// Register the level
	r.levels[metadata.Value] = metadata
	r.names[metadata.Name] = metadata.Value

	// Notify callbacks
	r.notifyCallbacks(metadata)

	return nil
}

// Get retrieves custom level metadata by integer value
func (r *Registry) Get(value int8) (*CustomLevelMetadata, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metadata, exists := r.levels[value]
	return metadata, exists
}

// GetByName retrieves custom level metadata by name
func (r *Registry) GetByName(name string) (*CustomLevelMetadata, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	value, exists := r.names[name]
	if !exists {
		return nil, false
	}

	metadata, exists := r.levels[value]
	return metadata, exists
}

// List returns all registered custom levels, sorted by priority
func (r *Registry) List() []*CustomLevelMetadata {
	r.mu.RLock()
	defer r.mu.RUnlock()

	levels := make([]*CustomLevelMetadata, 0, len(r.levels))
	for _, metadata := range r.levels {
		levels = append(levels, metadata)
	}

	sort.Slice(levels, func(i, j int) bool {
		return levels[i].Priority < levels[j].Priority
	})

	return levels
}

// Unregister removes a custom level from the registry
func (r *Registry) Unregister(value int8) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	metadata, exists := r.levels[value]
	if !exists {
		return fmt.Errorf("level value %d not found", value)
	}

	delete(r.levels, value)
	delete(r.names, metadata.Name)

	return nil
}

// Clear removes all custom levels from the registry
func (r *Registry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.levels = make(map[int8]*CustomLevelMetadata)
	r.names = make(map[string]int8)
}

// OnLevelRegistered registers a callback for when new levels are registered
func (r *Registry) OnLevelRegistered(callback func(*CustomLevelMetadata)) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.callbacks = append(r.callbacks, callback)
}

// validateMetadata ensures the metadata is valid
func (r *Registry) validateMetadata(metadata *CustomLevelMetadata) error {
	if metadata == nil {
		return errors.New("metadata cannot be nil")
	}

	if metadata.Name == "" {
		return errors.New("level name cannot be empty")
	}

	// Check if the value is in a valid custom range
	if !isCustomRange(metadata.Value) {
		return fmt.Errorf("level value %d conflicts with built-in levels", metadata.Value)
	}

	// Check for conflicts with existing custom levels
	if existing, exists := r.levels[metadata.Value]; exists {
		return fmt.Errorf("level value %d is already registered by level '%s'", metadata.Value, existing.Name)
	}

	if existing, exists := r.names[metadata.Name]; exists {
		return fmt.Errorf("level name '%s' is already registered with value %d", metadata.Name, existing)
	}

	return nil
}

// checkBuiltinConflicts ensures no conflicts with built-in levels
func (r *Registry) checkBuiltinConflicts(value int8) error {
	// Built-in levels: -1 (Debug), 0 (Info), 1 (Warn), 2 (Error), 3 (DPanic), 4 (Panic), 5 (Fatal)
	builtinValues := map[int8]string{
		-1: "DebugLevel",
		0:  "InfoLevel",
		1:  "WarnLevel",
		2:  "ErrorLevel",
		3:  "DPanicLevel",
		4:  "PanicLevel",
		5:  "FatalLevel",
	}

	if builtinName, exists := builtinValues[value]; exists {
		return fmt.Errorf("cannot register custom level with value %d, conflicts with built-in %s",
			value, builtinName)
	}

	return nil
}

// notifyCallbacks notifies all registered callbacks
func (r *Registry) notifyCallbacks(metadata *CustomLevelMetadata) {
	for _, callback := range r.callbacks {
		callback(metadata)
	}
}

// isCustomRange returns true if the level value is in a custom level range
// This avoids import cycles by implementing the logic directly here
func isCustomRange(value int8) bool {
	switch value {
	case -1, 0, 1, 2, 3, 4, 5:
		return false // These are built-in levels
	default:
		return true // All other values are available for custom levels
	}
}
