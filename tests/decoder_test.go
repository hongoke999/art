package tests

import (
	"testing"
	"art-decoder/cmd"
)

func TestDecode_ValidInputs(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"ABC[10 D]EFG", "ABCDDDDDDDDDDEFG"},
		{"[5 #][5 -_]-[5 #]", "#####-_-_-_-_-_-#####"},
		{"X[3 Y]Z", "XYYYZ"},
	}

	for _, test := range tests {
		result, err := cmd.Decode(test.input)
		if err != nil {
			t.Errorf("Unexpected error for input %s", test.input)
		}
		if result != test.expected {
			t.Errorf("For input %s, expected %s but got %s", test.input, test.expected, result)
		}
	}
}

func TestDecode_InvalidInputs(t *testing.T) {
	invalidInputs := []string{
		"[A #]",
		"[5#]",
		"[5 ]",
		"[5 _][3 @",
	}

	for _, input := range invalidInputs {
		_, err := cmd.Decode(input)
		if err == nil {
			t.Errorf("Expected error for input %s, but got none", input)
		}
	}
}
