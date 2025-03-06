package main

import (
	"art-decoder/cmd"
	"art-decoder/ioutils"
	"bufio"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" {
		fmt.Printf("\n%sDecode Usage:%s\n\n", ioutils.Underline, ioutils.Reset)
		fmt.Printf("go run . %s\"encoded string\"%s\t\t(For single line input)\n", ioutils.SoftYellow, ioutils.Reset)
		fmt.Printf("go run . %s--multi-line%s\t\t\t(For multi line input)\n", ioutils.Cyan, ioutils.Reset)
		fmt.Printf("go run . %s\"<file path>\"%s\t\t\t(For file input)\n", ioutils.Green, ioutils.Reset)
		fmt.Printf("\n%sEncode Usage:%s\n\n", ioutils.Underline, ioutils.Reset)
		fmt.Printf("go run . %s\"decoded string\"%s %s--encode%s\t(For single line input)\n", ioutils.SoftYellow, ioutils.Reset, ioutils.Gray, ioutils.Reset)
		fmt.Printf("go run . %s--multi-line%s %s--encode%s\t\t(For multi line input)\n", ioutils.Cyan, ioutils.Reset, ioutils.Gray, ioutils.Reset)
		fmt.Printf("go run . %s\"<file path>\"%s %s--encode%s\t\t(For file input)\n\n", ioutils.Green, ioutils.Reset, ioutils.Gray, ioutils.Reset)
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
		if isEncoded {			
			decoded, err := cmd.Decode(inp)
			if err != nil {
				// fmt.Println(err)
				fmt.Print("\nError\n\n")
				return
			} 
			fmt.Println(decoded)
		} else {
			encoded, err := cmd.Encode(inp)
			if err != nil {
				// fmt.Println(err)
				fmt.Print("\nError\n\n")
				return
			} 
			fmt.Println(encoded)
		}
	}
}