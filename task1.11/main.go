// ### Генератор степеней числа

package main

import (
	"fmt"
	"math"
)

func main() {
	square := powerFunc(2)
	fmt.Println(square(4))
	fmt.Println(square(5))
	cube := powerFunc(3)
	fmt.Println(cube(2))
	fmt.Println(cube(3))
}

func powerFunc(exp int) func(int) int {
	square := func(m int) int {
		switch {
		case exp == 2:
			n := int(math.Pow(float64(m), float64(exp)))
			return n
		case exp == 3:
			n := int(math.Pow(float64(m), float64(exp)))
			return n
		default:
			return 0
		}

	}
	return square

}
