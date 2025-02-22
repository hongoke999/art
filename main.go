package main

import (
	"art-decoder/cmd"
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . \"INPUT\" OR go run . --multi-line <optional>")
		return
	}

	// Input can come from CLI arguments as a string, file path OR from stdin as multi-line
	var input []string

	path := os.Args[1]

	// Check is the argument is file path
	if isFilePath(path) {
		// Read the input file
		file, err := os.Open(path)
		if err != nil {
			fmt.Println("Error opening file:", err)
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		var line string
		for scanner.Scan() { // Read line by line
			line = scanner.Text()
			input = append(input, line)
		}

		if err := scanner.Err(); err != nil {
			panic(err)
		}
	} else {

		input = getMultiLineInputString(os.Args)

	}

	// Check for decoding or encoding mode
	for _, inp := range input {
		if isEncoded(inp) {
			decoded, err := cmd.Decode(inp)
			if err != nil {
				// fmt.Println("Error")
				fmt.Println(err)
				return
			} else {
				fmt.Println(decoded)
				// return
			}
	} else {
		encoded := cmd.Encode(inp)
		fmt.Println(encoded)
	}
	}
}

// ***********************************************************************************************************************************************

func getMultiLineInputString(path []string) []string {
	var input []string
	// Check for multi-line flag
	isMultiLine := false
	// inputArgs := os.Args[1:]
	inputArgs := path[1:]

	if inputArgs[len(inputArgs)-1] == "--multi-line" {
		isMultiLine = true
		inputArgs = inputArgs[1:]
	}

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

func isFilePath(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false // File does not exist or an error occurred
	}
	return !info.IsDir() // Ensure it's a file, not a directory
}

// func containsBrackets(s string) bool {
// 	return strings.Contains(s, "[") && strings.Contains(s, "]") && containsNumbers(s)
// }

// Function to check if a string contains any numbers
// func containsNumbers(s string) bool {
// 	for _, char := range s {
// 		if unicode.IsDigit(char) {
// 			return true
// 		}
// 	}
// 	return false
// }

// Check if [5 #] pattern exist in a string
func isEncoded(input string) bool {
	re := regexp.MustCompile(`\[\d+\s+[^]]+\]`) 
	match := re.FindString(input)
	return match != ""
}
