// ### Генератор последовательности чисел

package main

import "fmt"

func main() {
	next := sequenceGenerator()
	next()
	next()
	next()
	next()
}

func sequenceGenerator() func() {
	n := 0
	m := func() {
		n += 1
		fmt.Println(n)
	}
	return m
}
