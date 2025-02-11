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

// TestDecode verifies the correctness of the Decode function.
func TestDecode(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		hasError bool
	}{
		// ✅ Test simple cases
		{"[5 #]", "#####", false},
		{"[3 A]B[2 C]", "AAABCC", false},

		// ✅ Test spaces inside brackets
		{"[4 -_]", "-_-_-_-_", false},

		// ✅ Test single characters (should remain unchanged)
		{"ABC", "ABC", false},

		// ✅ Test numbers inside text
		{"A[2 1]B", "A11B", false},

		// ✅ Test multi-line support
		{"Line1: [3 A]\nLine2: [2 B]", "Line1: AAA\nLine2: BB", false},

		// ✅ Test special characters
		{"[3 @][4 #]", "@@@####", false},

		// ✅ Test unbalanced brackets (Error expected)
		{"[3 X", "", true},
		{"3 X]", "", true},

		// ✅ Test missing repeat count (Error expected)
		{"[ X]", "", true},

		// ✅ Test non-numeric repeat count (Error expected)
		{"[X Y]", "", true},

		// ✅ Test empty repeat sequence (Error expected)
		{"[3 ]", "", true},

		// ✅ Test nested brackets (Should be invalid)
		{"[2 [3 A]]", "", true},

		// ✅ Test missing space separator (Error expected)
		{"[3A]", "", true},

		// ✅ Test empty input (Should return empty)
		{"", "", false},
	}

	for _, test := range tests {
		output, err := cmd.Decode(test.input)
		if test.hasError {
			if err == nil {
				t.Errorf("For input %q, expected an error but got none", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("For input %q, expected %q but got error %v", test.input, test.expected, err)
			} else if output != test.expected {
				t.Errorf("For input %q, expected %q but got %q", test.input, test.expected, output)
			}
		}
	}
}