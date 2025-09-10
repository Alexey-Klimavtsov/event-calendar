package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Alexey-Klimavtsov/event-calendar/calendar"
	"github.com/Alexey-Klimavtsov/event-calendar/events"
	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
)

type Cmd struct {
	calendar *calendar.Calendar
}

var suggestion = []prompt.Suggest{
	{Text: "add", Description: "Добавить событие"},
	{Text: "list", Description: "Показать все события"},
	{Text: "remove", Description: "Удалить событие"},
	{Text: "update", Description: "Обновить событие"},
	{Text: "help", Description: "Показать справку"},
	{Text: "addReminder", Description: "Добавить напоминание"},
	{Text: "cancelReminder", Description: "Отменить напоминание"},
	{Text: "exit", Description: "Выйти из программы"},
}

func NewCmd(c *calendar.Calendar) *Cmd {
	return &Cmd{
		calendar: c,
	}
}

func (c *Cmd) executor(input string) {
	parts, err := shlex.Split(input)
	if err != nil {
		fmt.Println("Ошибка парсинга команды")
		return
	}
	cmd := strings.ToLower(parts[0])

	switch cmd {
	case "add":
		if len(parts) < 4 {
			fmt.Println("Формат: add \"название события\" \"дата и время\" \"приоритет\"")
			return
		}

		title := parts[1]
		date := parts[2]
		priority := events.Priority(parts[3])

		e, err := c.calendar.AddEvent(title, date, priority)
		if err != nil {
			fmt.Println("Ошибка добавления:", err)
		} else {
			fmt.Println("Событие:", e.Title, "добавлено")
		}

	case "addreminder":
		if len(parts) < 3 {
			fmt.Println("Формат: addReminder \"текст напоминания\" \"дата и время или интервал до события\"")
			return
		}

		title := parts[1]
		dateStr := parts[2]
		fmt.Println("Выберите номер события для добавления напоминания или \"q\" для отмены")
		id, err := chooseTask(c.calendar)
		if err != nil {
			fmt.Println(err)
			return
		}

		err = c.calendar.SetEventReminder(id, title, dateStr)
		if err != nil {
			fmt.Println("Ошибка добавления напоминания:", err)
		} else {
			fmt.Println("Напоминание установлено")
		}

	case "cancelreminder":
		fmt.Println("Выберите номер события для добавления напоминания или \"q\" для отмены")
		id, err := chooseTask(c.calendar)
		if err != nil {
			fmt.Println(err)
			return
		}

		err = c.calendar.CancelEventReminder(id)
		if err != nil {
			fmt.Println("Ошибка удаления напоминания:", err)
		} else {
			fmt.Println("Напоминание отменено")
		}

	case "remove":
		fmt.Println("Выберите номер события для удаления или \"q\" для отмены:")
		id, err := chooseTask(c.calendar)
		if err != nil {
			fmt.Println(err)
			return
		}
		c.calendar.DeleteEvent(id)
		fmt.Println("событие удалено")

	case "update":
		if len(parts) < 4 {
			fmt.Println("Формат: add \"название события\" \"дата и время\" \"приоритет\"")
			return
		}
		title := parts[1]
		date := parts[2]
		priority := events.Priority(parts[3])
		fmt.Println("Выберите номер события для update или \"q\" для отмены:")
		id, err := chooseTask(c.calendar)
		if err != nil {
			fmt.Println(err)
			return
		}
		c.calendar.EditEvent(id, title, date, priority)

	case "list":
		c.calendar.ShowEvents()

	case "help":
		for _, command := range suggestion {
			fmt.Println(command.Text, "-", command.Description)
		}

	case "exit":
		c.calendar.Save()
		os.Exit(0)

	default:
		fmt.Println("Неизвестная команда:")
		fmt.Println("Введите 'help' для списка команд")

	}

	fmt.Println(">>", input)
}

func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {

	return prompt.FilterHasPrefix(suggestion, d.GetWordBeforeCursor(), true)
}

func (c *Cmd) Run() {
	p := prompt.New(
		c.executor,
		c.completer,
		prompt.OptionPrefix("> "),
	)
	p.Run()
}

func chooseTask(c *calendar.Calendar) (string, error) {
	events := c.GetEvents()
	for index, event := range events {
		fmt.Printf("%d: - %s\n", index, event.Title)
	}

	fmt.Println(">")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	text := scanner.Text()
	eventIndex, err := strconv.Atoi(text)
	if err != nil {
		return "", err
	}

	if text == "q" {
		return "", errors.New("операция отменена")
	}

	if eventIndex > len(events)-1 || eventIndex < 0 {
		return "", errors.New("введен не корректный номер задачи")
	}

	return events[eventIndex].ID, nil
}
