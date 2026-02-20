// ### Динамическое выделение памяти и изменение среза через указатель
package main

import "fmt"

func main() {
	nums := []int{1, 2, 3}
	appendValue(&nums, 4)
	appendValue(&nums, 5)
	fmt.Println(nums)
}
func appendValue(slice *[]int, value int) {
	*slice = append(*slice, value)
}
