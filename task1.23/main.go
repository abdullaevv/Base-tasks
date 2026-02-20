// ### Реализация системы бронирования билетов

package main

import (
	"errors"
	"fmt"
)

type Ticket struct {
	ID            int
	PassengerName string
	Destination   string
}

type BookingSystem struct {
	Tickets map[int]Ticket
}

func NewBookingSystem() BookingSystem {
	return BookingSystem{
		Tickets: make(map[int]Ticket),
	}
}

func main() {
	bs := NewBookingSystem()
	bs.BookTicket(1, "Иван", "Москва")

	fmt.Println(bs.GetTicket(1))    // {1 Иван Москва}, nil
	fmt.Println(bs.CancelTicket(1)) // nil
	fmt.Println(bs.GetTicket(1))    // Ошибка: билет не найден

}

func (bs *BookingSystem) BookTicket(id int, name, destination string) error {
	_, ok := bs.Tickets[id]
	if ok {
		return errors.New("Такой билет уже есть")
	}

	m := Ticket{
		ID:            id,
		PassengerName: name,
		Destination:   destination,
	}
	bs.Tickets[id] = m
	return nil

}

func (bs *BookingSystem) CancelTicket(id int) error {
	_, ok := bs.Tickets[id]
	if !ok {
		return errors.New("Такого билета нет что бы удалить")
	}
	delete(bs.Tickets, id)
	return nil
}

func (bs *BookingSystem) GetTicket(id int) (Ticket, error) {
	p, ok := bs.Tickets[id]
	if !ok {
		return Ticket{}, errors.New("Такого билета нет")
	}
	return p, nil
}
