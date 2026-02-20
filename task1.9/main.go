package main

import (
	"fmt"
	"strconv"
)

func main() {
	m := reversNumber(-12567890)
	fmt.Println(m)
}
func reversNumber(n int) int {
	minus := n < 0

	// преобразуем число в строку и дальше в руны
	defStr := strconv.Itoa(n)
	defRune := []rune(defStr)

	// если число отрицательное — убираем знак
	if minus {
		defRune = defRune[1:]
	}

	// разворачиваем срез
	for i := 0; i < len(defRune)/2; i++ {
		mirror := len(defRune) - 1 - i
		defRune[i], defRune[mirror] = defRune[mirror], defRune[i]
	}
	reversedStr := string(defRune)

	// возвращаем знак
	if minus {
		reversedStr = "-" + reversedStr
	}

	result, err := strconv.Atoi(reversedStr)
	if err != nil {
		fmt.Println(err)
	}

	return result
}
