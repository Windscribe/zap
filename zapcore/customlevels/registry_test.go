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
	"testing"

	"go.uber.org/zap/internal/color"
)

func TestRegistry_Register(t *testing.T) {
	registry := NewRegistry()

	metadata := NewCustomLevelMetadata("NOTICE", 6, color.Cyan)

	err := registry.Register(metadata)
	if err != nil {
		t.Errorf("Failed to register level: %v", err)
	}

	if retrieved, exists := registry.Get(6); !exists {
		t.Error("Level not found after registration")
	} else if retrieved.Name != "NOTICE" {
		t.Errorf("Expected level name 'NOTICE', got '%s'", retrieved.Name)
	}
}

func TestRegistry_GetByName(t *testing.T) {
	registry := NewRegistry()

	metadata := NewCustomLevelMetadata("NOTICE", 6, color.Cyan)
	registry.Register(metadata)

	if retrieved, exists := registry.GetByName("NOTICE"); !exists {
		t.Error("Level not found by name")
	} else if retrieved.Value != 6 {
		t.Errorf("Expected level value 6, got %d", retrieved.Value)
	}
}

func TestRegistry_List(t *testing.T) {
	registry := NewRegistry()

	// Register levels in non-sequential order
	err1 := registry.Register(NewCustomLevelMetadata("HIGH", 10, color.Red))
	err2 := registry.Register(NewCustomLevelMetadata("LOW", -10, color.Blue))
	err3 := registry.Register(NewCustomLevelMetadata("MEDIUM", 6, color.Green))

	if err1 != nil {
		t.Errorf("Failed to register HIGH level: %v", err1)
	}
	if err2 != nil {
		t.Errorf("Failed to register LOW level: %v", err2)
	}
	if err3 != nil {
		t.Errorf("Failed to register MEDIUM level: %v", err3)
	}

	levels := registry.List()

	if len(levels) != 3 {
		t.Errorf("Expected 3 levels, got %d", len(levels))
	}

	// Check that levels are sorted by priority (value)
	if levels[0].Value != -10 || levels[1].Value != 6 || levels[2].Value != 10 {
		t.Errorf("Levels not sorted correctly: %v", levels)
	}
}

func TestRegistry_BuiltinConflictHandling(t *testing.T) {
	registry := NewRegistry()

	// Try to register at InfoLevel (0) - should fail
	metadata := NewCustomLevelMetadata("CUSTOM_INFO", 0, color.Blue)

	err := registry.Register(metadata)
	if err == nil {
		t.Error("Expected error when registering at built-in level value")
	}

	// Try to register at DebugLevel (-1) - should fail
	metadata2 := NewCustomLevelMetadata("CUSTOM_DEBUG", -1, color.Magenta)

	err = registry.Register(metadata2)
	if err == nil {
		t.Error("Expected error when registering at built-in level value")
	}
}

func TestRegistry_DuplicateNameHandling(t *testing.T) {
	registry := NewRegistry()

	// Register first level
	metadata1 := NewCustomLevelMetadata("NOTICE", 6, color.Cyan)
	err := registry.Register(metadata1)
	if err != nil {
		t.Errorf("Failed to register first level: %v", err)
	}

	// Try to register another level with same name - should fail
	metadata2 := NewCustomLevelMetadata("NOTICE", 7, color.Blue)
	err = registry.Register(metadata2)
	if err == nil {
		t.Error("Expected error when registering duplicate name")
	}
}

func TestRegistry_DuplicateValueHandling(t *testing.T) {
	registry := NewRegistry()

	// Register first level
	metadata1 := NewCustomLevelMetadata("NOTICE", 6, color.Cyan)
	err := registry.Register(metadata1)
	if err != nil {
		t.Errorf("Failed to register first level: %v", err)
	}

	// Try to register another level with same value - should fail
	metadata2 := NewCustomLevelMetadata("ALERT", 6, color.Red)
	err = registry.Register(metadata2)
	if err == nil {
		t.Error("Expected error when registering duplicate value")
	}
}

func TestRegistry_Validation(t *testing.T) {
	registry := NewRegistry()

	// Test empty name
	metadata1 := NewCustomLevelMetadata("", 6, color.Cyan)
	err := registry.Register(metadata1)
	if err == nil {
		t.Error("Expected error when registering level with empty name")
	}
}

func TestRegistry_Unregister(t *testing.T) {
	registry := NewRegistry()

	metadata := NewCustomLevelMetadata("NOTICE", 6, color.Cyan)
	registry.Register(metadata)

	// Verify level exists
	if _, exists := registry.Get(6); !exists {
		t.Error("Level not found after registration")
	}

	// Unregister level
	err := registry.Unregister(6)
	if err != nil {
		t.Errorf("Failed to unregister level: %v", err)
	}

	// Verify level no longer exists
	if _, exists := registry.Get(6); exists {
		t.Error("Level still exists after unregistration")
	}

	// Try to unregister non-existent level
	err = registry.Unregister(127)
	if err == nil {
		t.Error("Expected error when unregistering non-existent level")
	}
}

func TestRegistry_Callbacks(t *testing.T) {
	registry := NewRegistry()
	callbackCalled := false
	callbackLevel := ""

	registry.OnLevelRegistered(func(metadata *CustomLevelMetadata) {
		callbackCalled = true
		callbackLevel = metadata.Name
	})

	metadata := NewCustomLevelMetadata("NOTICE", 6, color.Cyan)
	registry.Register(metadata)

	if !callbackCalled {
		t.Error("Callback was not called when level was registered")
	}

	if callbackLevel != "NOTICE" {
		t.Errorf("Expected callback level 'NOTICE', got '%s'", callbackLevel)
	}
}

func TestGlobalRegistry_Singleton(t *testing.T) {
	registry1 := GlobalRegistry()
	registry2 := GlobalRegistry()

	if registry1 != registry2 {
		t.Error("GlobalRegistry should return the same instance")
	}
}

func TestRegistry_ConcurrentAccess(t *testing.T) {
	registry := NewRegistry()
	done := make(chan bool)

	// Start multiple goroutines to test concurrent access
	for i := 0; i < 10; i++ {
		go func(id int) {
			metadata := NewCustomLevelMetadata("LEVEL"+string(rune(id)), int8(id+10), color.Blue)
			registry.Register(metadata)
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all levels were registered
	levels := registry.List()
	if len(levels) != 10 {
		t.Errorf("Expected 10 levels, got %d", len(levels))
	}
}
