package main

import (
	"fmt"
	"math"
)

// Использование интерфейса Shape для работы с фигурами

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct { // Структура прямоугольника
	Width  float64
	Height float64
}
type Circle struct { // Структура круга
	Radius float64
}

func printShapeInfo(s Shape) {
	p := s.Perimeter()
	a := s.Area()
	fmt.Printf("Периметр: %.2f\n", p)
	fmt.Printf("Площадь: %.2f\n", a)
}

func (r Rectangle) Area() float64 { // Площадь прямоугольника
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 { // Периметр прямоугольника
	return 2 * (r.Width + r.Height)
}

func (c Circle) Area() float64 { // Площадь круга
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 { // Периметр круга
	return 2 * math.Pi * c.Radius
}

func main() {
	r := Rectangle{Width: 5, Height: 10}
	c := Circle{Radius: 3}
	printShapeInfo(r)
	printShapeInfo(c)
}
