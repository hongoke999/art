package main

import (
	"art-decoder/cmd"
	"art-decoder/ioutils"
	"bufio"
	"fmt"
	"os"
)

const (
	Reset  = "\033[0m"
	Green  = "\033[32m"
	Cyan 	 = "\033[36m"
	SoftYellow = "\033[38;5;143m"
	Gray 	 = "\033[90m"
	Underline = "\033[4m"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" {
		fmt.Printf("\n%sDecode Usage:%s\n\n", Underline, Reset)
		fmt.Printf("go run . %s\"encoded string\"%s\n", SoftYellow, Reset)
		fmt.Printf("go run . %s--multi-line%s\n", Cyan, Reset)
		fmt.Printf("go run . %s\"<file path>\"%s\n", Green, Reset)
		fmt.Printf("\n%sEncode Usage:%s\n\n", Underline, Reset)
		fmt.Printf("go run . %s\"decoded string\"%s %s--encode\n%s", SoftYellow, Reset, Gray, Reset)
		fmt.Printf("go run . %s--multi-line%s %s--encode\n%s", Cyan, Reset, Gray, Reset)
		fmt.Printf("go run . %s\"<file path>\"%s %s--encode\n\n%s", Green, Reset, Gray, Reset)
		return
	}

	// Input can come from CLI arguments as a string, file path OR from stdin as multi-line
	var input []string

	path := os.Args[1]

	// Check is the argument is file path
	if ioutils.IsFilePath(path) {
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
		input = ioutils.GetMultiLineInput(os.Args)
	}

	isEncoded := true
	if os.Args[len(os.Args)-1] == "--encode" {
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