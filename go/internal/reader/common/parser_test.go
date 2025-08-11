// ./internal/common/parser_test.go
package common

import (
	"regexp"
	"testing"
)

func Test_MetadataRegex(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectMatch bool
	}{
		{
			name:        "simple directive without value",
			input:       "-- @enable_experimental",
			expectMatch: true,
		},
		{
			name:        "directive with value",
			input:       "-- @version: 1.2.3",
			expectMatch: true,
		},
		{
			name:        "indented with extra dashes",
			input:       "    --- @filed: my_id db.int64",
			expectMatch: true,
		},
		{
			name:        "complex param value",
			input:       "-- @param: name string, age int, active bool",
			expectMatch: true,
		},
		{
			name:        "no space after dashes",
			input:       "--@test: value",
			expectMatch: true,
		},
		{
			name:        "tab indentation",
			input:       "\t---- @name: MyFunction",
			expectMatch: true,
		},
		{
			name:        "not a metadata comment",
			input:       "// regular comment",
			expectMatch: false,
		},
		{
			name:        "single dash",
			input:       "- @not_metadata",
			expectMatch: false,
		},
		{
			name:        "missing @ symbol",
			input:       "-- version: 1.0",
			expectMatch: false,
		},
		{
			name:        "empty directive",
			input:       "-- @empty:",
			expectMatch: true,
		},
		{
			name:        "No : after @",
			input:       "-- @no_colon value value",
			expectMatch: true,
		},
		{
			name:        "sql",
			input:       "SELECT * FROM users WHERE id = 1",
			expectMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			regex, err := regexp.Compile(metadataRegex)
			if err != nil {
				t.Fatalf("Failed to compile regex: %v", err)
			}

			matches := regex.MatchString(tt.input)

			if matches != tt.expectMatch {
				t.Errorf("Expected match: %v, got: %v for input: %s", tt.expectMatch, matches, tt.input)
			}
		})
	}
}

func Test_MetadataParser(t *testing.T) {
	parser := NewMetadataParser()

	tests := []struct {
		name     string
		line     string
		expected []Metadata
	}{
		{
			name: "simple directive without value",
			line: "-- @enable_experimental",
			expected: []Metadata{
				{Type: "enable_experimental", Values: []string{}},
			},
		},
		{
			name: "directive with value",
			line: "-- @version: 1.2.3",
			expected: []Metadata{
				{Type: "version", Values: []string{"1.2.3"}},
			},
		},
		{
			name: "complex param value",
			line: "-- @param: name string, age int, active bool",
			expected: []Metadata{
				{Type: "param", Values: []string{"name", "string"}},
				{Type: "param", Values: []string{"age", "int"}},
				{Type: "param", Values: []string{"active", "bool"}},
			},
		},
		{
			name: "indented with extra dashes",
			line: "    --- @field: my_id db.int64",
			expected: []Metadata{
				{Type: "field", Values: []string{"my_id", "db.int64"}},
			},
		},
		{
			name: "no space after dashes",
			line: "--@test: value",
			expected: []Metadata{
				{Type: "test", Values: []string{"value"}},
			},
		},
		{
			name: "multiple values with different quantities",
			line: "-- @param: name, age int",
			expected: []Metadata{
				{Type: "param", Values: []string{"name"}},
				{Type: "param", Values: []string{"age", "int"}},
			},
		},
		{
			name: "Regular comment",
			line: "-- This is a regular comment",
			expected: []Metadata{},
		},
		{
			name: "multiple complex values",
			line: "-- @complex: value1 value.1 value_1 map[string]int time.Time *[]string",
			expected: []Metadata{
				{Type: "complex", Values: []string{"value1", "value.1", "value_1", "map[string]int", "time.Time", "*[]string"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parser.ParseMetadata(tt.line)
			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d metadata items, got %d for line: %s", len(tt.expected), len(result), tt.line)
				return
			}

			for i, meta := range result {
				if meta.Type != tt.expected[i].Type || !equalStringSlices(meta.Values, tt.expected[i].Values) {
					t.Errorf("Expected metadata %v, got %v for line: %s", tt.expected[i], meta, tt.line)
				}
			}
		})
	}
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
