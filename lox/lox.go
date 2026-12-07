package lox

import (
	"fmt"
	"os"

	// "github.com/ahmadmuhamadi/loxodrome/lox"
)

var HadError bool
func Tokenize(source string) {
	line := 1
	for i := 0; i < len(source); i++ {
		c := source[i]
		switch c {
		case '\n':
			line++
		case '(':
			fmt.Println("LEFT_PAREN ( null")
		case ')':
			fmt.Println("RIGHT_PAREN ) null")
		case '}':
			fmt.Println("RIGHT_BRACE } null")
		case '{':
			fmt.Println("LEFT_BRACE { null")
		case ',':
			fmt.Println("COMMA , null")
		case '.':
			fmt.Println("DOT . null")
		case '-':
			fmt.Println("MINUS - null")
		case '+':
			fmt.Println("PLUS + null")
		case ';':
			fmt.Println("SEMICOLON ; null")
		case '*':
			fmt.Println("STAR * null")	
		default:
			fmt.Fprintf(os.Stderr, "[line %d] Error: Unexpected character: %c\n", line, c)
			HadError = true
		}
	}
	fmt.Println("EOF  null")
}