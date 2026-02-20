// Обратный map: ключи становятся значениями и наоборот

package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2, "c": 1}
	fmt.Println(invertMap(m))
}

func invertMap(m map[string]int) map[int]string {
	newMap := make(map[int]string)

	for key, value := range m {
		newMap[value] = key
	}

	return newMap
}
