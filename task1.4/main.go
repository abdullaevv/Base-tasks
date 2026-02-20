// Определение наибольшего из трёх чисел

package main

import "fmt"

func main() {
	a := maxOfThree(2112, 32223, 1121)
	fmt.Println(a)
}

func maxOfThree(a, b, c int) int {
	if a >= b && a >= c {
		return a
	} else if b >= a && b > c {
		return b
	}
	return c
}
