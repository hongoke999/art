package cmd

import (
	"strings"
	"fmt"
	"unicode"
)

// Encode compresses repeated characters into a compact format.
func Encode(input string) string {
	var output strings.Builder
	length := len(input)

	// Iterate through input
	for i := 0; i < length; {
		char := input[i]
		count := 1

		// Count consecutive occurrences
		for i+1 < length && input[i+1] == char {
			count++
			i++
		}

		// Encode if character repeats, otherwise write as is
		if count > 2 || isNonAlphanumeric(rune(char)) && isNotControlCharacter(rune(char)) {
			output.WriteString(fmt.Sprintf("[%d %c]", count, char))
		} else {			
			chars := strings.Repeat(string(char), count)
			output.WriteString(chars)
			
		}

		// Move to next character
		i++
	}

	return output.String()
}

func isNonAlphanumeric(ch rune) bool {
	return !unicode.IsLetter(ch) && !unicode.IsDigit(ch)
}

func isNotControlCharacter(ch rune) bool {
	return !unicode.IsControl(ch)
}