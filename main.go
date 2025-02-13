package main

import (
	"fmt"
	"os"
	"art-decoder/cmd"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [--encode|--decode] \"INPUT\"")
		return
	}

	// Check for encoding mode
	if os.Args[1] == "--encode" {
		input := os.Args[2]
		encoded := cmd.Encode(input)
		fmt.Println(encoded)
		return
	}

	// Default mode: decoding
	input := os.Args[1]
	decoded, err := cmd.Decode(input)
	if err != nil {
		// fmt.Println("Error")
		fmt.Println(err)
	} else {
		fmt.Println(decoded)
	}
}












