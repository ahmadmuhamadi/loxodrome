package lox

import "fmt"

var HadError bool
func Tokenize(source string) {
	for i := 0; i < len(source); i++ {
		c := source[i]
		switch c {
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
		}
	}
	fmt.Println("EOF  null")
}