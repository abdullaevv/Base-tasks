// ### Объединение двух map, суммируя одинаковые ключи

package main

import "fmt"

func main() {
	m1 := map[string]int{"apple": 5, "banana": 3}
	m2 := map[string]int{"banana": 2, "orange": 4}
	fmt.Println(mergeMaps(m1, m2))

}

func mergeMaps(m1, m2 map[string]int) map[string]int {
	m3 := make(map[string]int)

	for key, value := range m1 {
		v, ok := m3[key]
		if ok {
			m3[key] = v + value
		} else {
			m3[key] = value
		}
	}
	for key, value := range m2 {
		v, ok := m3[key]
		if ok {
			m3[key] = v + value
		} else {
			m3[key] = value
		}
	}
	return m3
}
