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
		fmt.Println("Ошибка загрузки events: " + loadErr.Error())
	}

	ls := storage.NewJsonStorage("logs.json")
	cli := cmd.NewCmd(c, ls)
	loadErr = cli.LoadLogs()
	if loadErr != nil {
		fmt.Println("Ошибка загрузки логов: " + loadErr.Error())
	}

	cli.Run()

	defer func() {
		fmt.Println("Сохранение перед выходом...")
		err := c.Save()
		if err != nil {
			fmt.Println("Error:", err)
		}
	}()
}
