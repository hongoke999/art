package main

import (
	"fmt"
	"os"
	"art-decoder/cmd"
)

func main() {
	// Ensure an argument is provided
	if len(os.Args) < 2 {
		fmt.Println("Usage: art-decoder <encoded_string>")
		os.Exit(1)
	}

	// Read input from command line
	input := os.Args[1]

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


