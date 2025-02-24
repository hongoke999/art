package ioutils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	Reset  = "\033[0m"
	Green  = "\033[32m"
	Cyan 	 = "\033[36m"
	SoftYellow = "\033[38;5;143m"
	Yellow = "\033[33m"
	Gray 	 = "\033[90m"
	Underline = "\033[4m"
)

func isMultiLine(args []string) (bool, []string) {
	isMultiLine := false
	inputArgs := args[1:]

	// Ensure the --multi-line flag is the last argument
	if args[1] == "--multi-line" {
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
		if (len(args) > 1 && args[1] == "--encode") || (len(args) > 2 && args[2] == "--encode") {
			fmt.Printf("\n%sCtrl+D <linux or macOS> - OR - Ctrl+Z Enter <Windows> to finish:%s\n\nEnter text art to be encoded.\n\n", Yellow, Reset)
		} else {
			fmt.Printf("\n%sCtrl+D <linux or macOS> - OR - Ctrl+Z Enter <Windows> to finish:%s\n\nEnter encoded text to be converted to text art.\n\n", Yellow, Reset)
		}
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