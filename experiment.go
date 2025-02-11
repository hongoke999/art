package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"bufio"
	"os"
)

func main() {
	// Ensure an argument is provided
	if len(os.Args) < 2 {
		fmt.Println("Usage: art-decoder [--multi-line] <encoded_string>")
		os.Exit(1)
	}

	// Check for multi-line flag
	multiLine := false
	inputArgs := os.Args[1:]

	if inputArgs[0] == "--multi-line" {
		multiLine = true
		inputArgs = inputArgs[1:]
	}

	// Read input
	var input string
	if multiLine {
		// Read from standard input (multi-line mode)
		fmt.Println("Enter multi-line encoded text (Ctrl+D to finish):")
		scanner := bufio.NewScanner(os.Stdin)
		var lines []string
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		input = strings.Join(lines, "\n")
	} else {
		// Read from command-line argument
		input = inputArgs[0]
		// Convert literal "\n" to actual newlines
		input = strings.ReplaceAll(input, `\n`, "\n")
	}

	// Decode input
	decoded, err := Decode(input)
	if err != nil {
		fmt.Println("\nError\n")
		fmt.Println(err, "\n")
		os.Exit(1)
	}

	// Print decoded output
	fmt.Println(decoded)
}


// Decode expands encoded sequences like "[5 #]" → "#####"
func Decode(input string) (string, error) {
	var output strings.Builder
	re := regexp.MustCompile(`\[(\d+) (.*?)\]`)

	// Detect unbalanced brackets using a stack
	stack := 0
	for _, char := range input {
		if char == '[' {
			stack++
		} else if char == ']' {
			stack--
			if stack < 0 {
				return "", fmt.Errorf("Error: Unbalanced brackets")
			}
		}
	}
	if stack != 0 {
		return "", fmt.Errorf("Error: Unbalanced brackets")
	}

	// Process matches
	cursor := 0
	matches := re.FindAllStringSubmatchIndex(input, -1)

	for _, match := range matches {
		output.WriteString(input[cursor:match[0]])

		// Extract repeat count and character sequence
		countStr := input[match[2]:match[3]]
		repeatSeq := input[match[4]:match[5]]

		// Ensure repeat sequence is not empty
		if repeatSeq == "" {
			return "", fmt.Errorf("Error: Empty repeat sequence in %s", input[match[0]:match[1]])
		}

		// Convert count to integer
		count, err := strconv.Atoi(countStr)
		if err != nil {
			return "", fmt.Errorf("Error: Invalid repeat count '%s'", countStr)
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
