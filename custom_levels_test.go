package zap

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/internal/color"
	"go.uber.org/zap/zapcore"
)

func TestCustomLevels(t *testing.T) {
	// Clear any existing custom levels
	ClearCustomLevels()

	// Test registering a custom level
	err := RegisterCustomLevel("NOTICE", 6, color.Cyan)
	if err != nil {
		t.Fatalf("Failed to register custom level: %v", err)
	}

	// Test retrieving the custom level
	level, exists := GetCustomLevel("NOTICE")
	if !exists {
		t.Fatal("Custom level not found after registration")
	}

	if level != 6 {
		t.Errorf("Expected level value 6, got %d", level)
	}

	// Test that the level string representation works
	if level.String() != "NOTICE" {
		t.Errorf("Expected level string 'NOTICE', got '%s'", level.String())
	}

	// Test that the level capital string representation works
	if level.CapitalString() != "NOTICE" {
		t.Errorf("Expected level capital string 'NOTICE', got '%s'", level.CapitalString())
	}

	// Test that the level is recognized as custom
	if !level.IsCustom() {
		t.Error("Level should be recognized as custom")
	}

	// Test that custom level metadata can be retrieved
	metadata := level.Custom()
	if metadata == nil {
		t.Fatal("Custom level metadata should not be nil")
	}

	if metadata.Name != "NOTICE" {
		t.Errorf("Expected metadata name 'NOTICE', got '%s'", metadata.Name)
	}
}

func TestCustomLevelsWithLogger(t *testing.T) {
	// Clear any existing custom levels
	ClearCustomLevels()

	// Create a buffer to capture output
	var buf bytes.Buffer

	// Create logger with custom levels
	logger := NewWithCustomLevels(
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(NewDevelopmentEncoderConfig()),
			zapcore.AddSync(&buf),
			zapcore.DebugLevel,
		),
		CustomLevelOption{Name: "NOTICE", Value: 6, Color: "cyan"},
		CustomLevelOption{Name: "TRACE", Value: 7, Color: "black"},
	)

	// Test logging with custom levels
	noticeLevel, exists := GetCustomLevel("NOTICE")
	if !exists {
		t.Fatal("NOTICE level not found")
	}

	traceLevel, exists := GetCustomLevel("TRACE")
	if !exists {
		t.Fatal("TRACE level not found")
	}

	// Log messages with custom levels
	logger.Log(noticeLevel, "This is a notice message")
	logger.Log(traceLevel, "This is a trace message")

	// Debug: print the actual output
	t.Logf("Actual output: %s", buf.String())

	// Check that output contains the custom level names
	if !bytes.Contains(buf.Bytes(), []byte("NOTICE")) {
		t.Error("Output should contain 'NOTICE' level")
	}
	if !bytes.Contains(buf.Bytes(), []byte("TRACE")) {
		t.Error("Output should contain 'TRACE' level")
	}
}

func TestCustomLevelsParsing(t *testing.T) {
	// Clear any existing custom levels
	ClearCustomLevels()

	// Register custom levels
	err1 := RegisterCustomLevel("NOTICE", 6, color.Cyan)
	if err1 != nil {
		t.Fatalf("Failed to register NOTICE level: %v", err1)
	}

	err2 := RegisterCustomLevel("TRACE", 7, color.Black)
	if err2 != nil {
		t.Fatalf("Failed to register TRACE level: %v", err2)
	}

	// Debug: check if levels are registered
	noticeLevel, exists := GetCustomLevel("NOTICE")
	if !exists {
		t.Fatal("NOTICE level not found after registration")
	}
	t.Logf("NOTICE level registered with value: %d", noticeLevel)

	traceLevel2, exists := GetCustomLevel("TRACE")
	if !exists {
		t.Fatal("TRACE level not found after registration")
	}
	t.Logf("TRACE level registered with value: %d", traceLevel2)

	// Test parsing custom level names
	noticeLevel, err := zapcore.ParseLevel("NOTICE")
	if err != nil {
		t.Fatalf("Failed to parse 'NOTICE' level: %v", err)
	}
	if noticeLevel != 6 {
		t.Errorf("Expected level value 6, got %d", noticeLevel)
	}

	traceLevel, err := zapcore.ParseLevel("TRACE")
	if err != nil {
		t.Fatalf("Failed to parse 'TRACE' level: %v", err)
	}
	if traceLevel != 7 {
		t.Errorf("Expected level value 7, got %d", traceLevel)
	}

	// Test case-insensitive parsing
	noticeLevelLower, err := zapcore.ParseLevel("notice")
	if err != nil {
		t.Fatalf("Failed to parse 'notice' level: %v", err)
	}
	if noticeLevelLower != 6 {
		t.Errorf("Expected level value 6, got %d", noticeLevelLower)
	}

	// Debug: check what level was actually parsed
	t.Logf("Parsed 'notice' as level: %d", noticeLevelLower)
}

func TestCustomLevelsConflicts(t *testing.T) {
	// Clear any existing custom levels
	ClearCustomLevels()

	// Test that we can't register a level at a built-in level value
	err := RegisterCustomLevel("CUSTOM_INFO", 0, color.Blue) // 0 is InfoLevel
	if err == nil {
		t.Error("Expected error when registering at built-in level value")
	}

	// Test that we can't register a level with duplicate name
	RegisterCustomLevel("UNIQUE", 10, color.Red)
	err = RegisterCustomLevel("UNIQUE", 11, color.Blue)
	if err == nil {
		t.Error("Expected error when registering duplicate name")
	}

	// Test that we can't register a level with duplicate value
	RegisterCustomLevel("FIRST", 20, color.Green)
	err = RegisterCustomLevel("SECOND", 20, color.Yellow)
	if err == nil {
		t.Error("Expected error when registering duplicate value")
	}
}

func TestCustomLevelsBetweenExistingLevels(t *testing.T) {
	ClearCustomLevels()

	// Test inserting a NOTICE level between INFO and WARN
	noticeLevel, err := RegisterCustomLevelBetween("NOTICE", zapcore.InfoLevel, zapcore.WarnLevel, color.Blue)
	require.NoError(t, err)
	require.True(t, noticeLevel.IsCustom())

	// Debug: print the actual values
	t.Logf("NOTICE level: %d (InfoLevel: %d, WarnLevel: %d)", int8(noticeLevel), int8(zapcore.InfoLevel), int8(zapcore.WarnLevel))

	// Verify the level value is outside the built-in range but maintains proper ordering
	levelValue := int8(noticeLevel)
	require.True(t, levelValue > 1, "NOTICE level should be greater than WarnLevel (1), got %d", levelValue)
	require.True(t, levelValue < 100, "NOTICE level should be less than 100, got %d", levelValue)

	// Test inserting a TRACE level below DEBUG
	traceLevel, err := RegisterCustomLevelBetween("TRACE", zapcore.DebugLevel, zapcore.InfoLevel, color.Cyan)
	require.NoError(t, err)
	require.True(t, traceLevel.IsCustom())

	// Debug: print the actual values
	t.Logf("TRACE level: %d (DebugLevel: %d, InfoLevel: %d)", int8(traceLevel), int8(zapcore.DebugLevel), int8(zapcore.InfoLevel))

	// Verify the level value is outside the built-in range but maintains proper ordering
	traceValue := int8(traceLevel)
	require.True(t, traceValue < -1, "TRACE level should be less than DebugLevel (-1), got %d", traceValue)

	// Test inserting a CRITICAL level between ERROR and DPANIC
	criticalLevel, err := RegisterCustomLevelBetween("CRITICAL", zapcore.ErrorLevel, zapcore.DPanicLevel, color.Red)
	require.NoError(t, err)
	require.True(t, criticalLevel.IsCustom())

	// Debug: print the actual values
	t.Logf("CRITICAL level: %d (ErrorLevel: %d, DPanicLevel: %d)", int8(criticalLevel), int8(zapcore.ErrorLevel), int8(zapcore.DPanicLevel))

	// Verify the level value is outside the built-in range but maintains proper ordering
	criticalValue := int8(criticalLevel)
	require.True(t, criticalValue > 2, "CRITICAL level should be greater than ErrorLevel (2), got %d", criticalValue)
	require.True(t, criticalValue < 100, "CRITICAL level should be less than 100, got %d", criticalValue)

	// Test that we can retrieve these levels by name
	retrievedNotice, exists := GetCustomLevel("NOTICE")
	require.True(t, exists)
	require.Equal(t, noticeLevel, retrievedNotice)

	retrievedTrace, exists := GetCustomLevel("TRACE")
	require.True(t, exists)
	require.Equal(t, traceLevel, retrievedTrace)

	retrievedCritical, exists := GetCustomLevel("CRITICAL")
	require.True(t, exists)
	require.Equal(t, criticalLevel, retrievedCritical)

	// Test that the levels maintain proper semantic ordering relative to built-in levels
	// We use the IsBetween function to check semantic ordering rather than direct int8 comparisons
	require.True(t, traceLevel.IsBetween(zapcore.DebugLevel, zapcore.InfoLevel), "TRACE should be semantically between DEBUG and INFO")
	require.True(t, noticeLevel.IsBetween(zapcore.InfoLevel, zapcore.WarnLevel), "NOTICE should be semantically between INFO and WARN")
	require.True(t, criticalLevel.IsBetween(zapcore.ErrorLevel, zapcore.DPanicLevel), "CRITICAL should be semantically between ERROR and DPANIC")
}

func TestCustomLevelsBetweenExistingLevelsErrors(t *testing.T) {
	ClearCustomLevels()

	// Test error when lower level >= higher level
	_, err := RegisterCustomLevelBetween("INVALID", zapcore.WarnLevel, zapcore.InfoLevel, color.Red)
	require.Error(t, err)
	require.Contains(t, err.Error(), "lower level must be less than higher level")

	// Test error when trying to register between same level
	_, err = RegisterCustomLevelBetween("INVALID", zapcore.InfoLevel, zapcore.InfoLevel, color.Red)
	require.Error(t, err)
	require.Contains(t, err.Error(), "lower level must be less than higher level")
}
