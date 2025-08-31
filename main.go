package main

import (
	"fmt"

	"github.com/Alexey-Klimavtsov/event-calendar/calendar"
	"github.com/Alexey-Klimavtsov/event-calendar/cmd"
	"github.com/Alexey-Klimavtsov/event-calendar/storage"
)

func main() {
	s := storage.NewJsonStorage("calendar.json")
	c := calendar.NewCalendar(s)
	loadErr := c.Load()
	if loadErr != nil {
		fmt.Println("Ошибка загрузки данных:", loadErr)
	}

	cli := cmd.NewCmd(c)
	cli.Run()
	c.ShowEvents()

	_, err := c.AddEvent("Лечь спать", "2025/08/03 12:30", "low")
	if err != nil {
		fmt.Println("Ошибка добавления задачи", err)
	}

	event2, err := c.AddEvent("Проснуться", "2025-08-03 16:30", "low")
	if err != nil {
		fmt.Println("Ошибка добавления задачи", err)
	}

	event3, err := c.AddEvent("Сходить на море", "2025-08-03 19:30", "medium")
	if err != nil {
		fmt.Println("Ошибка добавления задачи", err)
	}

	event4, err := c.AddEvent("Доделать Go", "2025-08-03 23:30", "low")
	if err != nil {
		fmt.Println("Ошибка добавления задачи", err)
	}

	c.ShowEvents()
	c.DeleteEvent(event3.ID)
	editErr1 := c.EditEvent(event2.ID, "mixt", "2025/08/03 12:30", "high")
	if editErr1 != nil {
		fmt.Println("Ошибка:", editErr1)
	}
	editErr2 := c.EditEvent(event4.ID, "Сделать React", "2025/08/04 02:30", "high")
	if editErr2 != nil {
		fmt.Println("Ошибка:", editErr2)
	}
	c.ShowEvents()

	defer func() {
		fmt.Println("Сохранение перед выходом...")
		err := c.Save()
		if err != nil {
			fmt.Println("Error:", err)
		}
	}()
}
