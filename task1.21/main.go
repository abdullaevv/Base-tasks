//  Метод структуры: расчёт площади прямоугольника

package main

import "fmt"

type Rectangle struct {
	Width  float64
	Height float64
}

func main() {
	b := Rectangle{Width: 5, Height: 10}
	fmt.Println(b.Area())
}
func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}
