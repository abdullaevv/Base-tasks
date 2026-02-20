// Объединение двух срезов с последующей сортировкой

package main

import (
	"fmt"
	"sort"
)

func main() {
	m := mergeAndSort([]int{23, 13, 13}, []int{122, 121, 12})
	fmt.Println(m)
}

func mergeAndSort(arr1, arr2 []int) []int {

	arr3 := make([]int, 0, len(arr1)+len(arr2))

	arr3 = append(arr3, arr1...)
	arr3 = append(arr3, arr2...)

	sort.Ints(arr3)
	return arr3
}
