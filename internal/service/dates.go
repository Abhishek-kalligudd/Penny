package service

import (
	"fmt"
	"time"
)

const dateLayout = "2006-01-02"
const monthLayout = "2006-01"

func ParseDate(raw string) (time.Time, error) {
	t, err := time.Parse(dateLayout, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("date must be YYYY-MM-DD")
	}
	return t, nil
}

func ValidateOccurredOn(raw string, now time.Time) error {
	d, err := ParseDate(raw)
	if err != nil {
		return err
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	maxDate := today.AddDate(1, 0, 0)
	if d.After(maxDate) {
		return fmt.Errorf("date cannot be more than 1 year in the future")
	}
	return nil
}

func ParseMonth(raw string) (from string, to string, days int, err error) {
	t, err := time.Parse(monthLayout, raw)
	if err != nil {
		return "", "", 0, fmt.Errorf("month must be YYYY-MM")
	}
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1)
	return first.Format(dateLayout), last.Format(dateLayout), last.Day(), nil
}

func ResolveDateRange(month, from, to string, now time.Time) (string, string, error) {
	if month != "" {
		if from != "" || to != "" {
			return "", "", fmt.Errorf("cannot specify both month and from/to")
		}
		f, t, _, err := ParseMonth(month)
		return f, t, err
	}

	if from == "" && to == "" {
		f, t, _, err := ParseMonth(now.UTC().Format(monthLayout))
		return f, t, err
	}

	if from == "" || to == "" {
		return "", "", fmt.Errorf("both from and to are required when specifying a custom date range")
	}

	fd, err := ParseDate(from)
	if err != nil {
		return "", "", err
	}
	td, err := ParseDate(to)
	if err != nil {
		return "", "", err
	}
	if fd.After(td) {
		return "", "", fmt.Errorf("from date cannot be after to date")
	}
	return from, to, nil
}
