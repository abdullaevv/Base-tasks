// Обмен значений двух переменных через указатели

package main

import "fmt"

func main() {
	x, y := 10, 20
	swap(&x, &y)
	fmt.Println(x, y)
}

func swap(a, b *int) {
	*a, *b = *b, *a
}
