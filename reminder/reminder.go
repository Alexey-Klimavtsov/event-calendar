package reminder

import (
	"errors"
	"fmt"
	"time"
)

type Reminder struct {
	Message string
	At      time.Time
	Sent    bool
}

func NewReminder(message string, at time.Time) (*Reminder, error) {
	timeNow := time.Now()
	if timeNow.After(at) {
		return nil, errors.New("назначена прошедшая дата")
	}

	return &Reminder{
		Message: message,
		At:      at,
		Sent:    false,
	}, nil
}

func (r *Reminder) Send() {
	if r.Sent {
		return
	}
	fmt.Println("Reminder!", r.Message)
	r.Sent = true
}

func (r *Reminder) Stop() {

}
