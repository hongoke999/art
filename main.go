package main

import (
	"art-decoder/cmd"
	"art-decoder/helpers"
	"bufio"
	"fmt"
	"os"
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
	if helpers.IsFilePath(path) {
		// Read the input file
		file, err := os.Open(path)
		if err != nil {
			fmt.Println("Error opening file:", err)
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		var line string

		// Read line by line
		for scanner.Scan() { 
			line = scanner.Text()
			input = append(input, line)
		}

		if err := scanner.Err(); err != nil {
			panic(err)
		}
	} else {
		// get the input from the console single line OR multi line
		input = helpers.GetMultiLineInput(os.Args)
	}

	isEncoded := true
	if (len(os.Args) > 1 && os.Args[1] == "--encode") || (len(os.Args) > 2 && os.Args[2] == "--encode") {
		isEncoded = false
	}

	// Check for decoding or encoding mode
	for _, inp := range input {
		if isEncoded {			// isEncoded(inp)
			decoded, err := cmd.Decode(inp)
			if err != nil {
				// fmt.Println(err)
				fmt.Println("\nError")
				return
			} 
			fmt.Println(decoded)
		} else {
			encoded := cmd.Encode(inp)
			fmt.Println(encoded)
		}
	}
}