// Функция поиска второго максимального элемента в срезе
// Если элементов меньше двух — возвращаем ошибку.

// fmt.Println(secondMax([]int{10, 20, 4, 45, 99})) // 45
// fmt.Println(secondMax([]int{5})) // ошибка

package main

import (
	"errors"
	"fmt"
)

func main() {
	i, err := secondMax([]int{21, 12, 32, 13, 443, 134, 434})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(i)
}

func secondMax(numb []int) (int, error) {

	if len(numb) < 2 {
		return 0, errors.New("Чисел меньше 2")
	}

	first := numb[0]
	second := numb[0]

	for _, i := range numb {
		if i > first {
			second = first
			first = i
		} else if i > second && i < first {
			second = i
		}

	}
	return second, nil

}
