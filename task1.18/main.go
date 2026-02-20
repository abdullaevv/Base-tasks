// Подсчёт количества вхождений слов

package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	fmt.Println(wordCount("hello, hello ! world! hello Hello world."))

}
func wordCount(text string) map[string]int {

	strLow := strings.ToLower(text)
	strFields := strings.Fields(strLow)

	m := make(map[string]int)
	for i, word := range strFields {
		strClean := strings.TrimFunc(word, func(r rune) bool {
			return !unicode.IsLetter(r)
		})
		strFields[i] = strClean

		if strClean == "" {
			continue
		}

		m[strClean] = m[strClean] + 1
	}
	return m
}
