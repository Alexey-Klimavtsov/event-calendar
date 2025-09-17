package cmd

import (
	"fmt"
	"sync"
	"time"

	"github.com/Alexey-Klimavtsov/event-calendar/storage"
)

type LogEntry struct {
	Time time.Time
	Msg  string
}

type Logs struct {
	mu      sync.Mutex
	entries []LogEntry
	storage storage.Store
}

func NewLogs(s storage.Store) *Logs {
	return &Logs{entries: make([]LogEntry, 0), storage: s}
}

func (l *Logs) Add(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t0 := time.Now()
	l.entries = append(l.entries, LogEntry{Time: t0, Msg: msg})
}

func (l *Logs) ShowLogs() {
	for _, log := range l.entries {
		fmt.Println(log.Time.Format("Jan _2 15:04:05")+":", log.Msg)
	}
}
