package reminder

import (
	"errors"
	"fmt"
	"time"
)

type Reminder struct {
	Message  string
	At       time.Time
	Sent     bool
	timer    *time.Timer
	notifier func(msg string)
}

var ErrDataMessage = errors.New("назначена прошедшая дата")
var ErrFindTimer = errors.New("timer для события не задан")
var ErrStopTimer = errors.New("не удалось остановить событие")

func NewReminder(message string, at time.Time, notify func(msg string)) (*Reminder, error) {
	timeNow := time.Now()
	if timeNow.After(at) {
		return nil, fmt.Errorf("can't create reminder: %w", ErrDataMessage)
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
		return fmt.Errorf("can't stop timer %w", ErrFindTimer)
	}

	ok := r.timer.Stop()
	if !ok {
		return fmt.Errorf("can't stop timer %w", ErrStopTimer)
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
