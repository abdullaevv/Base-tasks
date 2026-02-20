// Определение високосного года

package main

import "fmt"

func main() {
	i := isLeapYear(1903)
	fmt.Println(i)
}

func isLeapYear(year int) bool {
	if (year%4 == 0 && year%100 != 0) || year%400 == 0 {
		return true
	}
	return false
}
