// Реализация системы учёта товаров на складе

package main

import (
	"errors"
	"fmt"
)

type Product struct {
	ID       int
	Name     string
	Price    int
	Quantity int
}
type Inventory struct {
	Products map[int]Product
}

func NewInventory() Inventory {
	return Inventory{
		Products: make(map[int]Product),
	}
}
func (inv *Inventory) AddProduct(p Product) {
	inv.Products[p.ID] = p
}
func (inv *Inventory) SellProduct(id, qty int) error {
	p, ok := inv.Products[id]
	if !ok {
		return errors.New("товара не найден")
	}
	if p.Quantity < qty {
		return errors.New("недостаточно товара")
	}
	p.Quantity -= qty
	inv.Products[id] = p
	return nil
}

func main() {
	inv := NewInventory()
	inv.AddProduct(Product{ID: 1, Name: "Телефон", Price: 30000, Quantity: 10})
	fmt.Println(inv.SellProduct(1, 3)) // nil
	fmt.Println(inv.SellProduct(1, 8)) // Ошибка: недостаточно товара
}
