package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"art-decoder/cmd"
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
		fmt.Println("Enter multi-line encoded text [Ctrl+D (Linux/macOS) or Ctrl+Z + Enter (Windows) to finish]:")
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
	decoded, err := cmd.Decode(input)
	if err != nil {
		fmt.Println("\nError\n")
		fmt.Println(err, "\n")
		os.Exit(1)
	}

	// Print decoded output
	fmt.Println(decoded)
}


