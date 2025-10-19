package cmd

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/Alexey-Klimavtsov/event-calendar/calendar"
	"github.com/Alexey-Klimavtsov/event-calendar/events"
	"github.com/Alexey-Klimavtsov/event-calendar/logger"
	"github.com/Alexey-Klimavtsov/event-calendar/storage"
	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
)

type Cmd struct {
	calendar *calendar.Calendar
	wg       sync.WaitGroup
	logs     *Logs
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
	{Text: "log", Description: "Показать логи"},
}

func NewCmd(c *calendar.Calendar, s storage.Store) *Cmd {

	logs := NewLogs(s)
	return &Cmd{
		calendar: c,
		logs:     logs,
	}
}

func (c *Cmd) executor(input string) {
	input = strings.TrimSpace(input)
	if input == "" {
		return
	}

	c.logs.Add(input)
	parts, err := shlex.Split(input)
	if err != nil {
		c.calendar.Notify("Ошибка парсинга команды")
		return
	}
	cmd := strings.ToLower(parts[0])

	switch cmd {
	case "add":
		if len(parts) < 4 {
			c.calendar.Notify("Формат: add \"название события\" \"дата и время\" \"приоритет\"")
			return
		}

		title := parts[1]
		date := parts[2]
		priority := events.Priority(parts[3])

		e, err := c.calendar.AddEvent(title, date, priority)
		if err != nil {
			c.calendar.Notify("Ошибка добавления: " + err.Error())
		} else {
			c.calendar.Notify("Событие: " + e.Title + " добавлено")
		}

	case "addreminder":
		if len(parts) < 3 {
			c.calendar.Notify("Формат: addReminder \"текст напоминания\" \"дата и время или интервал до события\"")
			return
		}

		title := parts[1]
		dateStr := parts[2]
		c.calendar.Notify("Выберите номер события для добавления напоминания или \"q\" для отмены")
		id, err := chooseTask(c.calendar)
		if err != nil {
			c.calendar.Notify(err.Error())
			return
		}

		err = c.calendar.SetEventReminder(id, title, dateStr)
		if err != nil {
			if errors.Is(err, events.ErrTitleMessage) {
				c.calendar.Notify("Слишком короткий текст напоминания")
			} else {
				c.calendar.Notify("Ошибка добавления напоминания: " + err.Error())
			}
		} else {
			c.calendar.Notify("Напоминание установлено")
		}

	case "cancelreminder":
		c.calendar.Notify("Выберите номер события для добавления напоминания или \"q\" для отмены")
		id, err := chooseTask(c.calendar)
		if err != nil {
			c.calendar.Notify(err.Error())
			return
		}

		err = c.calendar.CancelEventReminder(id)
		if err != nil {
			c.calendar.Notify("Ошибка удаления напоминания:" + err.Error())
		} else {
			c.calendar.Notify("Напоминание отменено")
		}

	case "remove":
		c.calendar.Notify("Выберите номер события для удаления или \"q\" для отмены:")
		id, err := chooseTask(c.calendar)
		if err != nil {
			c.calendar.Notify(err.Error())
			return
		}
		c.calendar.DeleteEvent(id)
		c.calendar.Notify("событие удалено")

	case "update":
		if len(parts) < 4 {
			c.calendar.Notify("Формат: add \"название события\" \"дата и время\" \"приоритет\"")
			return
		}
		title := parts[1]
		date := parts[2]
		priority := events.Priority(parts[3])
		c.calendar.Notify("Выберите номер события для update или \"q\" для отмены:")
		id, err := chooseTask(c.calendar)
		if err != nil {
			c.calendar.Notify(err.Error())
			return
		}
		c.calendar.EditEvent(id, title, date, priority)

	case "list":
		c.calendar.ShowEvents()
	case "log":
		c.logs.ShowLogs()

	case "help":
		for _, command := range suggestion {
			c.calendar.Notify(command.Text + " - " + command.Description)
		}

	case "exit":
		logger.System("exit program")
		c.calendar.Save()
		c.SaveLogs()
		err := logger.Close()
		if err != nil {
			c.calendar.Notify("Не удалось закрыть файл лога")
		}

		close(c.calendar.Notification)
		c.wg.Wait()
		os.Exit(0)

	default:
		c.calendar.Notify("Неизвестная команда:")
		c.calendar.Notify("Введите 'help' для списка команд")

	}

	c.calendar.Notify(">> " + input)
}

func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {
	return prompt.FilterHasPrefix(suggestion, d.GetWordBeforeCursor(), true)
}

func (c *Cmd) Run() {
	logger.System("Start command line")
	c.wg.Add(1)

	go func() {
		defer c.wg.Done()
		for msg := range c.calendar.Notification {
			fmt.Println(msg)
			c.logs.Add(msg)
		}
		fmt.Println("notification channel closed")
	}()

	p := prompt.New(
		c.executor,
		c.completer,
		prompt.OptionPrefix("> "),
	)
	p.Run()
}

func (c *Cmd) LoadLogs() error {
	data, err := c.logs.storage.Load()
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, &c.logs.entries)
	return err
}

func (c *Cmd) SaveLogs() error {
	data, err := json.Marshal(c.logs.entries)
	if err != nil {
		c.calendar.Notify("Ошибка сериализации логов: " + err.Error())
		return err
	}

	err = c.logs.storage.Save(data)
	return err
}

func chooseTask(c *calendar.Calendar) (string, error) {
	events := c.GetEvents()
	for index, event := range events {
		fmt.Printf("%d: - %s\n", index, event.Title)
	}

	c.Notify(">")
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
