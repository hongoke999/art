package helpers

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func isMultiLine(args []string) (bool, []string) {
	isMultiLine := false
	inputArgs := args[1:]

	// Ensure the --multi-line flag is the last argument
	if args[len(args)-1] == "--multi-line" {
		isMultiLine = true
		inputArgs = inputArgs[1:]
	}
	return isMultiLine, inputArgs
}

func GetMultiLineInput(args []string) []string {
	var input []string

	isMultiLine, inputArgs := isMultiLine(args)

	// Read input
	if isMultiLine {
		// Read from standard input (multi-line mode)
		fmt.Println("Enter multi-line encoded or decoded text (Ctrl+D <linux or macOS> - OR - Ctrl+Z Enter <Windows> to finish):")
		scanner := bufio.NewScanner(os.Stdin)
		var lines []string
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		// input = strings.Join(lines, "\n")
		input = append(input, lines...)
	} else {
		// Read from command-line argument
		input = append(input, inputArgs[0])
		// Convert literal "\n" to actual newlines
		input[0] = strings.ReplaceAll(input[0], `\n`, "\n")
	}
	return input
}

func IsFilePath(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false // File does not exist or an error occurred
	}
	return !info.IsDir() // Ensure it's a file, not a directory
}