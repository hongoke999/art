package tests

import (
	"testing"

	"art-decoder/cmd"
)

func TestDecode_SingleLine(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"ABC[3 -]DEF", "ABC---DEF"},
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

func TestDecode_MultiLine(t *testing.T) {
	input := "Line1: [4 X]\nLine2: [3 Y]"
	expected := "Line1: XXXX\nLine2: YYY"

	result, err := cmd.Decode(input)
	if err != nil {
		t.Errorf("Unexpected error for multi-line input")
	}
	if result != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s", expected, result)
	}
}
