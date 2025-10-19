package main

import (
	"fmt"

	"github.com/Alexey-Klimavtsov/event-calendar/calendar"
	"github.com/Alexey-Klimavtsov/event-calendar/cmd"
	"github.com/Alexey-Klimavtsov/event-calendar/logger"
	"github.com/Alexey-Klimavtsov/event-calendar/storage"
)

func main() {
	logger.InitLogger("app.log")
	logger.System("start program")
	storageFileName := "calendar.json"
	s := storage.NewJsonStorage(storageFileName)
	c := calendar.NewCalendar(s)
	logger.Info("created storage with file: " + storageFileName)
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
