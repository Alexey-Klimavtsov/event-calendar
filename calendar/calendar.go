package calendar

import (
	"fmt"

	"github.com/Alexey-Klimavtsov/event-calendar/events"
	"github.com/araddon/dateparse"
)

var eventsMap = make(map[string]events.Event)

func AddEvent(title string, dateStr string) (events.Event, error) {
	e, err := events.NewEvent(title, dateStr)
	if err != nil {
		return events.Event{}, err
	}
	eventsMap[e.ID] = e
	return e, nil
}

func EditEvent(key string, title string, dateStr string) {
	date, err := dateparse.ParseAny(dateStr)
	if err != nil {
		fmt.Println("неверный формат даты")
		return
	}
	if !events.IsValidTitle(title) {
		fmt.Println("не корректное название события")
		return
	}
	event := eventsMap[key]
	event.Title = title
	event.StartAt = date
	eventsMap[key] = event
}

func DeleteEvent(key string) {
	delete(eventsMap, key)
}

func ShowEvents() {
	fmt.Println("Список событий:")
	for _, event := range eventsMap {
		fmt.Println(event.Title, "-", event.StartAt.Format("2006-01-02 15:04"))
	}
}
