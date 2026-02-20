//  Структура для работы с текстами (подсчёт слов, замена)

package main

import (
	"fmt"
	"strings"
	"unicode"
)

type TextProcessor struct {
	Text string
}

func (t *TextProcessor) WordCount() map[string]int {
	strLow := strings.ToLower(t.Text)
	strFields := strings.Fields(strLow)
	m := make(map[string]int)
	for i, v := range strFields {
		strClean := strings.TrimFunc(v, func(r rune) bool {
			return !unicode.IsLetter(r)
		})
		strFields[i] = strClean
		m[strClean] = m[strClean] + 1
	}
	return m

}

func (t *TextProcessor) ReplaceWord(old, new string) {
	var result []rune
	var word []rune

	flushWord := func() {
		if len(word) == 0 {
			return
		}

		original := string(word)
		if strings.ToLower(original) == old {
			if unicode.IsUpper(word[0]) {
				runes := []rune(new)
				if len(runes) > 0 {
					runes[0] = unicode.ToUpper(runes[0])
				}
				result = append(result, runes...)
			} else {
				result = append(result, []rune(new)...)
			}

		} else {
			result = append(result, word...)
		}
		word = nil
	}

	for _, r := range t.Text {
		if unicode.IsLetter(r) {
			word = append(word, r)
		} else {
			flushWord()
			result = append(result, r)
		}
	}

	flushWord()
	t.Text = string(result)
}
func main() {
	tp := TextProcessor{"Hello world, hello again!"}
	fmt.Println(tp.WordCount()) // map[hello:2 world:1 again:1]
	tp.ReplaceWord("hello", "hi")
	fmt.Println(tp.Text) // "Hi world, hi again!"
}
