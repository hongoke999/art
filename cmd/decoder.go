package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Decode expands encoded sequences like "[5 #]" → "#####"
func Decode(input string) (string, error) {
	var output strings.Builder

	// Regular expression to find patterns like "[5 #]"
	re := regexp.MustCompile(`\[(\d+) (.*?)\]`)

	// Track unprocessed part of input
	cursor := 0

	// Iterate through all matches
	matches := re.FindAllStringSubmatchIndex(input, -1)

	// Detect unbalanced brackets
	openBrackets := strings.Count(input, "[")
	closeBrackets := strings.Count(input, "]")
	if openBrackets != closeBrackets {
		return "", fmt.Errorf("Invalid format: unbalanced brackets")
	}

	// Detect invalid sequences
	invalidPattern := regexp.MustCompile(`\[.*?\]`) // Detects anything inside square brackets
	invalidMatches := invalidPattern.FindAllString(input, -1)

	for _, invalid := range invalidMatches {
		if !re.MatchString(invalid) { // If a bracketed section doesn't match the expected pattern
			return "", fmt.Errorf("Invalid format: %s", invalid)
		}
	}

	// Process valid sequences
	for _, match := range matches {
		// Append content before match
		output.WriteString(input[cursor:match[0]])

		// Extract repeat count and character sequence
		countStr := input[match[2]:match[3]]
		repeatSeq := input[match[4]:match[5]]

		// Ensure repeat sequence is not empty
		if repeatSeq == "" {
			return "", fmt.Errorf("Invalid format: missing repeat sequence in %s", input[match[0]:match[1]])
		}

		// Convert count to integer
		count, err := strconv.Atoi(countStr)
		if err != nil {
			return "", fmt.Errorf("Error parsing number: %s", countStr)
		}

		// Repeat the sequence
		output.WriteString(strings.Repeat(repeatSeq, count))

		// Move cursor forward
		cursor = match[1]
	}

	// Append remaining part of input
	output.WriteString(input[cursor:])

	return output.String(), nil
}
