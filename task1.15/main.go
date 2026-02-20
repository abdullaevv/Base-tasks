// Удаление элемента из слайса по индексу
package main

import "fmt"

func main() {
	fmt.Println(removeAtIndex([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, 8))
}

func removeAtIndex(arr []int, index int) []int {
	if index >= len(arr) || index < 0 {
		return arr
	}
	remove := append(arr[:index], arr[index+1:]...)
	return remove
}
