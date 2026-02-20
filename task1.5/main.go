// ### Функция для реверса строки (без встроенных функций)

package main

import "fmt"

func main() {
	fmt.Println(reverse("Привет"))
}

func reverse(s string) string {

	m := []rune(s)

	for i := 0; i < len(m)/2; i++ {
		mirror := len(m) - 1 - i
		temp_m := m[i]
		m[i] = m[mirror]
		m[mirror] = temp_m

	}
	return string(m)

}
