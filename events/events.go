package events

import (
	"errors"
	"fmt"
	"time"

	"github.com/Alexey-Klimavtsov/event-calendar/reminder"
	"github.com/google/uuid"
)

type Event struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	StartAt  time.Time `json:"start_at"`
	Priority Priority
	Reminder *reminder.Reminder
}

var ErrTitleMessage = errors.New("не валидный заголовок напоминания")

func NewEvent(title string, dateStr string, priority Priority) (*Event, error) {
	date, err := ValidateEventData(title, dateStr, priority)
	if err != nil {
		return &Event{}, err
	}

	return &Event{
		ID:       getNextID(),
		Title:    title,
		StartAt:  date,
		Priority: priority,
		Reminder: nil,
	}, nil
}

func (e *Event) UpdateEvent(title string, dateStr string, priority Priority) error {
	date, err := ValidateEventData(title, dateStr, priority)
	if err != nil {
		return err
	}

	e.Title = title
	e.StartAt = date
	e.Priority = priority
	return nil
}

func (e *Event) AddReminder(message string, at time.Time, notify func(msg string)) error {
	if !IsValidTitle(message) {
		return fmt.Errorf("can't create reminder: %w", ErrTitleMessage)
	}

	reminder, err := reminder.NewReminder(message, at, notify)
	if err != nil {
		return fmt.Errorf("can't create reminder: %w", err)
	}

	e.Reminder = reminder
	reminder.Start()
	return nil
}

func (e *Event) RemoveReminder() error {
	if e.Reminder == nil {
		return errors.New("напоминание не установлено")
	}

	return e.Reminder.Stop()
}

func getNextID() string {
	return uuid.New().String()
}
