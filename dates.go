package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// startOfToday returns midnight of the current local day, so date-only
// comparisons ignore the time of day.
func startOfToday() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

// weekdays maps day names (and common abbreviations) to time.Weekday.
var weekdays = map[string]time.Weekday{
	"sunday": time.Sunday, "sun": time.Sunday,
	"monday": time.Monday, "mon": time.Monday,
	"tuesday": time.Tuesday, "tue": time.Tuesday, "tues": time.Tuesday,
	"wednesday": time.Wednesday, "wed": time.Wednesday,
	"thursday": time.Thursday, "thu": time.Thursday, "thurs": time.Thursday,
	"friday": time.Friday, "fri": time.Friday,
	"saturday": time.Saturday, "sat": time.Saturday,
}

// parseDueDate converts a user-supplied date into a normalized YYYY-MM-DD
// string. It accepts an absolute date (2006-01-02), the keywords today,
// tomorrow and yesterday, day/week offsets (+3d, +2w, +5), and weekday
// names (monday..sunday or mon..sun, meaning the next such day on or after
// today).
func parseDueDate(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "", fmt.Errorf("empty date")
	}

	// Absolute date.
	if d, err := time.Parse(dateLayout, s); err == nil {
		return d.Format(dateLayout), nil
	}

	today := startOfToday()

	switch s {
	case "today":
		return today.Format(dateLayout), nil
	case "tomorrow":
		return today.AddDate(0, 0, 1).Format(dateLayout), nil
	case "yesterday":
		return today.AddDate(0, 0, -1).Format(dateLayout), nil
	}

	// Offsets like +3d, +2w, or +5 (days).
	if strings.HasPrefix(s, "+") {
		if d, err := parseOffset(s, today); err == nil {
			return d.Format(dateLayout), nil
		}
	}

	// Weekday names.
	if wd, ok := weekdays[s]; ok {
		return nextWeekday(today, wd).Format(dateLayout), nil
	}

	return "", fmt.Errorf("invalid date %q (use YYYY-MM-DD, today, tomorrow, +3d, +2w, or a weekday)", s)
}

// parseOffset interprets +Nd (days), +Nw (weeks), or +N (days) relative to from.
func parseOffset(s string, from time.Time) (time.Time, error) {
	body := strings.TrimPrefix(s, "+")
	unit := byte('d')
	if n := len(body); n > 0 && (body[n-1] == 'd' || body[n-1] == 'w') {
		unit = body[n-1]
		body = body[:n-1]
	}
	n, err := strconv.Atoi(body)
	if err != nil {
		return time.Time{}, err
	}
	if unit == 'w' {
		return from.AddDate(0, 0, n*7), nil
	}
	return from.AddDate(0, 0, n), nil
}

// nextWeekday returns the nearest date on or after `from` that falls on wd.
func nextWeekday(from time.Time, wd time.Weekday) time.Time {
	diff := (int(wd) - int(from.Weekday()) + 7) % 7
	return from.AddDate(0, 0, diff)
}

// normalizePriority maps user input to a canonical priority level.
func normalizePriority(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "high", "h", "1":
		return PriorityHigh, nil
	case "med", "medium", "m", "2":
		return PriorityMed, nil
	case "low", "l", "3":
		return PriorityLow, nil
	default:
		return "", fmt.Errorf("invalid priority %q (use high, med, or low)", s)
	}
}
