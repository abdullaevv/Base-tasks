// Функция, обрабатывающая панику внутри defer

package main

import "fmt"

func main() {
	safeFunc(func() {
		fmt.Println("Код..")
		panic("что то пошло не так")
	})
}

func safeFunc(f func()) {
	defer tryCatch()
	f()

}
func tryCatch() {
	if r := recover(); r != nil {
		fmt.Println("Ошибка:", r)
	}
}
