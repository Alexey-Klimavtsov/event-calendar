package calendar

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Alexey-Klimavtsov/event-calendar/events"
	"github.com/Alexey-Klimavtsov/event-calendar/storage"
	"github.com/araddon/dateparse"
)

type Calendar struct {
	calendarEvents map[string]*events.Event
	storage        storage.Store
	Notification   chan string
}

func NewCalendar(s storage.Store) *Calendar {
	return &Calendar{calendarEvents: make(map[string]*events.Event), storage: s, Notification: make(chan string)}
}

func (c *Calendar) AddEvent(title string, dateStr string, priority events.Priority) (*events.Event, error) {
	e, err := events.NewEvent(title, dateStr, priority)
	if err != nil {
		return &events.Event{}, err
	}
	c.calendarEvents[e.ID] = e
	return e, nil
}

func (c *Calendar) EditEvent(id string, title string, dateStr string, priority events.Priority) error {
	e, exist := c.calendarEvents[id]
	if !exist {
		return fmt.Errorf("event with key %q not found", id)
	}

	err := e.UpdateEvent(title, dateStr, priority)
	return err
}

func (c *Calendar) DeleteEvent(id string) {
	delete(c.calendarEvents, id)
}

func (c *Calendar) ShowEvents() {
	countEvents := len(c.calendarEvents)
	if countEvents == 0 {
		c.Notify("Список пуст")
		return
	}

	c.Notify("В списке " + strconv.Itoa(countEvents) + " событий:")
	for _, event := range c.calendarEvents {
		c.Notify("\t" + event.Title + "-" + event.StartAt.Format("2006-01-02 15:04"))
	}
}

func (c *Calendar) Save() error {
	data, err := json.Marshal(c.calendarEvents)
	if err != nil {
		c.Notify("Ошибка сериализации:" + err.Error())
		return err
	}

	err = c.storage.Save(data)
	return err
}

func (c *Calendar) Load() error {
	data, err := c.storage.Load()
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, &c.calendarEvents)
	return err
}

func (c *Calendar) SetEventReminder(id string, message string, dateStr string) error {
	var duration time.Duration
	date, err := dateparse.ParseLocal(dateStr)
	duration, errDur := time.ParseDuration(dateStr)

	if err != nil && errDur != nil {
		return errors.New("неверный формат: введите время в формате даты или промежутка времени")
	}

	e, exist := c.calendarEvents[id]
	if !exist {
		return fmt.Errorf("event with key %q not found", id)
	}

	if errDur == nil {
		date = e.StartAt.Add(-duration)
	}

	err = e.AddReminder(message, date, c.Notify)
	return err
}

func (c *Calendar) CancelEventReminder(id string) error {
	return c.calendarEvents[id].RemoveReminder()
}

func (c *Calendar) GetEvents() []events.Event {
	var events []events.Event
	for _, event := range c.calendarEvents {
		events = append(events, *event)
	}

	return events
}

func (c *Calendar) Notify(msg string) {
	c.Notification <- msg
}
