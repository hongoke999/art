package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Decode expands encoded sequences like "[5 #]" → "#####" and supports multi-line input.
func Decode(input string) (string, error) {
	var output strings.Builder

	// Regular expression to find patterns like "[5 #]"
	re := regexp.MustCompile(`\[(\d+) (.*?)\]`)

	// Check if input contains any encoded sequences
	matches := re.FindAllString(input, -1)
	if len(matches) == 0 && containsRepeatedSequences(input) {
		return "", fmt.Errorf("input appears to be already decoded or partially decoded")
	}

	// Split input into lines for processing
	lines := strings.Split(input, "\n")
	countLines := 0
	for i, line := range lines {
		var lineOutput strings.Builder
		cursor := 0
		countLines++

		// Validate unbalanced brackets
		if err := validateBrackets(line, countLines); err != nil {
			return "", err
		}

		// Detect invalid sequences
		if _, err := catchInvalidSequences(line, re); err != nil {
			return "", err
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
				return "", fmt.Errorf("missing repeat sequence in %s", line[match[0]:match[1]])
			}

			// Ensure no nested brackets allowed
			if hasNestedBrackets(line) {
				return "", fmt.Errorf("nested brackets not allowed")
			}

			// Convert count to integer
			count, err := parseValidNumber(countStr)
			if err != nil {
				return "", fmt.Errorf("invalid number format in %q: %w", line, err)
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

// Checks if a string contains repeated character sequences
func containsRepeatedSequences(s string) bool {
	seen := make(map[string]bool)
	words := strings.Fields(s) // Split by whitespace

	for _, word := range words {
		if seen[word] {
			return true // Found a repeated sequence
		}
		seen[word] = true
	}

	// Check for repeated character patterns
	for i := 1; i <= len(s)/2; i++ { // Consider substrings of different lengths
		for j := 0; j <= len(s)-i*2; j++ {
			if s[j:j+i] == s[j+i:j+i*2] {
				return true
			}
		}
	}

	return false
}

// ensures that the brackets are properly balanced
func validateBrackets(line string, lineCount int) error {
	stack := 0
	for _, ch := range line {
		if ch == '[' {
			stack++
		} else if ch == ']' {
			stack--
		}
		if stack < 0 {
			return fmt.Errorf("unbalanced brackets \"[\" on [line %v] -> %v", lineCount, line )
		}
	}
	if stack != 0 {
		return fmt.Errorf("unbalanced brackets \"]\" on [line %v] -> %v", lineCount, line)
	}
	return nil
}

// ensures the count is a positive, non-zero integer
func parseValidNumber(numStr string) (int, error) {
	// Ensure the string contains only digits and is not zero
	if matched, _ := regexp.MatchString(`^0$|[^0-9]`, numStr); matched {
		return 0, fmt.Errorf("must be a positive non-zero integer")
	}	
	
	// Convert to integer
	num, err := strconv.Atoi(numStr)
	if err != nil || num <= 0 {
		return 0, fmt.Errorf("must be a positive non-zero integer 2")
	}	
		
	return num, nil
}

// detects nested brackets
func hasNestedBrackets(s string) bool {
	count := 0 // Track open brackets

	for _, char := range s {
		if char == '[' {
			count++
			if count > 1 { // If more than one open bracket exists, it's nested
				return true
			}
		} else if char == ']' {
			count--
			if count < 0 { // More closing than opening brackets -> Invalid
				return false
			}
		}
	}

	// If count is not zero, brackets are unbalanced
	return false
}

// detects invalid sequences
func catchInvalidSequences(str string, re *regexp.Regexp) (string, error) {
	invalidPattern := regexp.MustCompile(`\[.*?\]`)
	invalidMatches := invalidPattern.FindAllString(str, -1)

	patterns := []string{`\[[\w]+\s.\]`,`\[\d+\s\]`,`\[\s+\]`,`\[\d+_.\]`,`\[\d+.\]`,`\[\s+.\]`, `\[-\d+\s+.\]`}
	specificInvalidPatterns := []*regexp.Regexp{}

	for _, pattern := range patterns {
		regex := regexp.MustCompile(pattern)
		specificInvalidPatterns = append(specificInvalidPatterns, regex)
	}

	for _, invalid := range invalidMatches {
		if !re.MatchString(invalid) {			
			if specificInvalidPatterns[0].MatchString(invalid) {
				return "", fmt.Errorf("%s is not a number", invalid[strings.Index(invalid, "[")+1:strings.Index(invalid, " ")]) 
			}
			if specificInvalidPatterns[1].MatchString(invalid) {
				return "", fmt.Errorf("empty repeat sequence")
			}
			if specificInvalidPatterns[2].MatchString(invalid) {
				return "", fmt.Errorf("empty brackets")
			}
			if specificInvalidPatterns[3].MatchString(invalid) {
				return "", fmt.Errorf("no space inside brackets")
			}
			if specificInvalidPatterns[4].MatchString(invalid) {
				return "", fmt.Errorf("missing space between number and sequence")
			}
			if specificInvalidPatterns[5].MatchString(invalid) {
				return "", fmt.Errorf("missing repeat count")
			}
			if specificInvalidPatterns[6].MatchString(invalid) {
				return "", fmt.Errorf("%s must be positive number", invalid[strings.Index(invalid, "[")+1:strings.Index(invalid, " ")])
			}
			return "", fmt.Errorf("invalid format: %s", invalid)
		}
	}
	return "", nil
}