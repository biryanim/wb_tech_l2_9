package utils

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestUnpack(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		err      error
		expected string
		//actual   string
	}{
		{
			name:     "OK with valid input",
			input:    "a4bc2d5e",
			err:      nil,
			expected: "aaaabccddddde",
		},
		{
			name:     "OK without numbers",
			input:    "abcd",
			err:      nil,
			expected: "abcd",
		},
		{
			name:     "OK empty string",
			input:    "",
			err:      nil,
			expected: "",
		},
		{
			name:     "OK with big number",
			input:    "f100",
			err:      nil,
			expected: "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
		},
		{
			name:     "OK with escaped symbols",
			input:    "qwe\\4\\5",
			err:      nil,
			expected: "qwe45",
		},
		{
			name:     "OK with escaped symbols and number",
			input:    "qwe\\45",
			err:      nil,
			expected: "qwe44444",
		},
		{
			name:     "OK with '\\\\5'",
			input:    "qwe\\\\5",
			err:      nil,
			expected: "qwe\\\\\\\\\\",
		},
		{
			name:     "OK with '\\510'",
			input:    "\\510",
			err:      nil,
			expected: "5555555555",
		},
		{
			name:     "NOT OK only numbers",
			input:    "510",
			err:      ErrInvalidString,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := Unpack(tt.input)
			assert.Equal(t, err, tt.err)
			assert.Equal(t, actual, tt.expected)
		})
	}
}
