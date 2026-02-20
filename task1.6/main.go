// Распознавание регистра символа

package main

import "fmt"

func main() {
	s := charCase(rune('в'))
	fmt.Println(s)
}

func charCase(r rune) string {

	switch {
	case r >= 'A' && r <= 'Z':
		return "Латинская заглавная"
	case r >= 'a' && r <= 'z':
		return "Латинская строчная"
	case r >= 'А' && r <= 'Я':
		return "Кириллическая заглавная"
	case r >= 'а' && r <= 'я':
		return "Кириллическая строчная"
	default:
		return "Все остальное"
	}
}
