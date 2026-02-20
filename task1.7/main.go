// Калькулятор с четырьмя операциями

package main

import "fmt"

func main() {
	i := calculator(1121, 10, "/")
	fmt.Println(i)
}

func calculator(a, b int, op string) int {

	switch {
	case op == "+":
		c := a + b
		return c
	case op == "-":
		c := a - b
		return c
	case op == "*":
		c := a * b
		return c
	case op == "/":
		if b == 0 {
			return 0
		}
		c := a / b
		return c
	default:
		return 0
	}
}
