package events

import (
	"errors"
	"regexp"
	"time"

	"github.com/araddon/dateparse"
)

func IsValidTitle(title string) bool {
	pattern := `^[a-zA-Z0-9а-яА-Я ,\.]{3,50}$`
	matched, err := regexp.MatchString(pattern, title)
	if err != nil {
		return false
	}
	return matched
}

func ValidateEventData(title string, dateStr string, priority Priority) (time.Time, error) {
	date, err := dateparse.ParseAny(dateStr)
	if err != nil {
		return date, errors.New("неверный формат даты")
	}
	if !IsValidTitle(title) {
		return date, errors.New("не корректное название события")
	}
	if err := priority.Validate(); err != nil {
		return date, err
	}
	return date, nil
}
