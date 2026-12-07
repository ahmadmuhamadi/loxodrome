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
		}
	}
	fmt.Println("EOF  null")
}