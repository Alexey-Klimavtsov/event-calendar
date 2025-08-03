package main

import (
	"fmt"

	"github.com/Alexey-Klimavtsov/event-calendar/calendar"
)

var eventsCounter = 0

func main() {
	_, err := calendar.AddEvent("Лечь спать", "2025/08/03 12:30")
	if err != nil {
		fmt.Println("Ошибка добавления задачи", err)
	}
	event2, err := calendar.AddEvent("Проснуться", "2025-08-03 16:30")
	if err != nil {
		fmt.Println("Ошибка добавления задачи", err)
	}
	event3, err := calendar.AddEvent("Сходить на море", "2025-08-03 19:30")
	if err != nil {
		fmt.Println("Ошибка добавления задачи", err)
	}
	event4, err := calendar.AddEvent("Доделать Go", "2025-08-03 23:30")
	if err != nil {
		fmt.Println("Ошибка добавления задачи", err)
	}

	calendar.ShowEvents()
	calendar.DeleteEvent(event3.ID)
	calendar.EditEvent(event2.ID, "Me", "2025/08/03 12:30")
	calendar.EditEvent(event4.ID, "Сделать React", "2025/08/04 02:30")
	calendar.ShowEvents()
}
