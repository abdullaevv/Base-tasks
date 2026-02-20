// Увеличение числа через указатель
package main

import "fmt"

func main() {
	n := 5
	increment(&n)
	fmt.Println(n)
}

func increment(ptr *int) {
	*ptr++
}
