package reminder

import (
	"errors"
	"time"
)

type Reminder struct {
	Message  string
	At       time.Time
	Sent     bool
	timer    *time.Timer
	notifier func(msg string)
}

func NewReminder(message string, at time.Time, notify func(msg string)) (*Reminder, error) {
	timeNow := time.Now()
	if timeNow.After(at) {
		return nil, errors.New("назначена прошедшая дата")
	}

	return &Reminder{
		Message:  message,
		At:       at,
		Sent:     false,
		notifier: notify,
	}, nil
}

func (r *Reminder) Send() {
	if r.Sent {
		return
	}
	r.notifier(r.Message)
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
	r.notifier("Напомнить в: " + r.At.String())
	t0 := time.Now()
	d := r.At.Sub(t0)
	r.notifier("duration:" + d.String())
	r.timer = time.AfterFunc(d, r.Send)
}
