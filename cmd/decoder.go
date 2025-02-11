package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Decode expands encoded sequences like "[5 #]" → "#####"
// Now supports multi-line input.
func Decode(input string) (string, error) {
	var output strings.Builder

	// Regular expression to find patterns like "[5 #]"
	re := regexp.MustCompile(`\[(\d+) (.*?)\]`)

	// Split input into lines for processing
	lines := strings.Split(input, "\n")

	for i, line := range lines {
		var lineOutput strings.Builder
		cursor := 0

		// Validate unbalanced brackets
		openBrackets := strings.Count(line, "[")
		closeBrackets := strings.Count(line, "]")
		if openBrackets != closeBrackets {
			return "", fmt.Errorf("Invalid format: unbalanced brackets")
		}

		// Detect invalid sequences
		invalidPattern := regexp.MustCompile(`\[.*?\]`)
		invalidMatches := invalidPattern.FindAllString(line, -1)

		for _, invalid := range invalidMatches {
			if !re.MatchString(invalid) {
				return "", fmt.Errorf("Invalid format: %s", invalid)
			}
		}

		// Process valid sequences
		matches := re.FindAllStringSubmatchIndex(line, -1)
		for _, match := range matches {
			// Append content before match
			lineOutput.WriteString(line[cursor:match[0]])

			// Extract repeat count and character sequence
			countStr := line[match[2]:match[3]]
			repeatSeq := line[match[4]:match[5]]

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
			lineOutput.WriteString(strings.Repeat(repeatSeq, count))

			// Move cursor forward
			cursor = match[1]
		}

		// Append remaining part of the line
		lineOutput.WriteString(line[cursor:])

		// Append processed line to output
		output.WriteString(lineOutput.String())

		// Preserve newlines
		if i < len(lines)-1 {
			output.WriteString("\n")
		}
	}

	return output.String(), nil
}
