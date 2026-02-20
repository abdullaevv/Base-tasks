//  Обработка деления на ноль с использованием recover

package main

import (
	"fmt"
)

func tryCatch() {
	if r := recover(); r != nil {
		fmt.Println("Error:", r)
	}
}

func safeDivide(a, b int) int {

	if b == 0 {
		defer tryCatch()
		panic("Деление на 0")
	}
	c := a / b
	return c
}
func main() {
	fmt.Println(safeDivide(10, 0))
}
