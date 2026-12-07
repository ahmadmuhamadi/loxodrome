package main

import (
	"fmt"
	"os"
	"github.com/ahmadmuhamadi/loxodrome/lox"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: ./your_program.sh tokenize <filename>")
		os.Exit(1)
	}

	command, filename := os.Args[1], os.Args[2]

	source, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}
	// for i := 0; i < len(source); i++ {
	// 		fmt.Println(string(source[i]))
	// }
	switch command {
	case "tokenize":
		lox.Tokenize(string(source))
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}

	if lox.HadError {
		os.Exit(65)
	}
}