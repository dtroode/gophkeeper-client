package handlers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrintJSON(t *testing.T) {
	data := map[string]interface{}{
		"status":  "success",
		"message": "test message",
		"id":      123,
	}

	err := PrintJSON(data)
	assert.NoError(t, err)
}

func TestPrintJSON_WithNil(t *testing.T) {
	err := PrintJSON(nil)
	assert.NoError(t, err)
}

func TestAtoiOrZero(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "valid number",
			input:    "123",
			expected: 123,
		},
		{
			name:     "valid number with spaces",
			input:    "  456  ",
			expected: 456,
		},
		{
			name:     "zero",
			input:    "0",
			expected: 0,
		},
		{
			name:     "invalid string",
			input:    "abc",
			expected: 0,
		},
		{
			name:     "empty string",
			input:    "",
			expected: 0,
		},
		{
			name:     "mixed string",
			input:    "123abc",
			expected: 0,
		},
		{
			name:     "negative number",
			input:    "-123",
			expected: -123,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := atoiOrZero(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
