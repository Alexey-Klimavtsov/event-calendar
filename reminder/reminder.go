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
	timer   *time.Timer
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

func (r *Reminder) Stop() error {
	if r.timer == nil {
		return errors.New("timer для события не задан")
	}

	ok := r.timer.Stop()
	if !ok {
		return errors.New("не удалось остановить событие")
	}

	return nil
}

func (r *Reminder) Start() {
	fmt.Println("Напомнить в:", r.At)
	t0 := time.Now()
	d := r.At.Sub(t0)
	fmt.Println("duration:", d)
	r.timer = time.AfterFunc(d, r.Send)
}
