// ### Сумма чисел от 1 до N
package main

import "fmt"

func main() {
	s := sumToN(5)
	fmt.Println(s)
}

func sumToN(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	return sum
}
