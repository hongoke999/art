package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"art-decoder/cmd"
)

func main() {		
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . [--encode|--decode] \"INPUT\" --multi-line <optional>")
		return
	}
	
	// Check for multi-line flag
	var input string
	multiLine := false
	inputArgs := os.Args[1:]

	if inputArgs[len(inputArgs)-1] == "--multi-line" {
		multiLine = true
		inputArgs = inputArgs[1:]
	} 

	// Read input
	if multiLine {
		// Read from standard input (multi-line mode)
		fmt.Println("Enter multi-line encoded or decoded text (Ctrl+D <linux or macOS> - OR - Ctrl+Z Enter <Windows> to finish):")
		scanner := bufio.NewScanner(os.Stdin)
		var lines []string
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		input = strings.Join(lines, "\n")
	} else {
		// Read from command-line argument
		input = inputArgs[1]
		// Convert literal "\n" to actual newlines
		input = strings.ReplaceAll(input, `\n`, "\n")
	}

	// Check for decoding mode
	if os.Args[1] == "--decode" {
		decoded, err := cmd.Decode(input)
		if err != nil {
			// fmt.Println("Error")
			fmt.Println(err)
			return
		} else {
			fmt.Println(decoded)
			// return
		}
	}

	// Check for encoding mode
	if os.Args[1] == "--encode" {
		encoded := cmd.Encode(input)
		fmt.Println(encoded)
		// return
	}
}












