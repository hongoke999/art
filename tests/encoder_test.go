package tests

import (
	"testing"

	"art-decoder/cmd"
)

// TestEncode function to verify the correctness of the Encode function.
func TestEncode(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		// ✅ Test basic repeated characters
		{"#####-----#####", "[5 #][5 -][5 #]"},
		{"AABBBCCCCCCDDD", "[2 A][3 B][6 C][3 D]"},

		// ✅ Test single characters (should remain unchanged)
		{"ABC", "ABC"},

		// ✅ Test spaces
		{"  ", "[2  ]"},
		{"A  B", "A[2  ]B"},

		// ✅ Test numbers and symbols
		{"1111!!??", "[4 1][2 !][2 ?]"},

		// ✅ Test multi-line input
		{"AAA\nBBBBB", "[3 A]\n[5 B]"},

		// ✅ Test empty string (should return empty)
		{"", ""},

		// ✅ Test special characters
		{"@@@@@####$$$$", "[5 @][4 #][4 $]"},
	}

	for _, test := range tests {
		output, err := cmd.Encode(test.input)
		if output != test.expected {
			t.Errorf("For input %q, expected %q but got %q", test.input, test.expected, output)
		}
		
		if err != nil {
			t.Errorf("For input %q, expected %q but got error %v", test.input, test.expected, err)
		} else if output != test.expected {
			t.Errorf("For input %q, expected %q but got %q", test.input, test.expected, output)
		}
	}
}
