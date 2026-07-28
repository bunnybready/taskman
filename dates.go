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

// parseDueDate converts a user-supplied date into a normalized string. It
// accepts an absolute date (2006-01-02), the keywords today, tomorrow and
// yesterday, day/week offsets (+3d, +2w, +5), and weekday names
// (monday..sunday or mon..sun, meaning the next such day on or after today).
//
// An optional time of day may follow the date, separated by a space, in
// 24-hour (14:30) or am/pm (2:30pm, 9am) form. When a time is present the
// result is normalized as "YYYY-MM-DD HH:MM"; otherwise as "YYYY-MM-DD".
func parseDueDate(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "", fmt.Errorf("empty date")
	}

	fields := strings.Fields(s)
	day, err := parseDatePart(fields[0])
	if err != nil {
		return "", err
	}

	if len(fields) < 2 {
		return day.Format(dateLayout), nil
	}

	hh, mm, err := parseTimePart(strings.Join(fields[1:], ""))
	if err != nil {
		return "", err
	}
	dt := time.Date(day.Year(), day.Month(), day.Day(), hh, mm, 0, 0, time.Local)
	return dt.Format(dateTimeLayout), nil
}

// parseDatePart parses just the date portion of a due value.
func parseDatePart(s string) (time.Time, error) {
	if d, err := time.ParseInLocation(dateLayout, s, time.Local); err == nil {
		return d, nil
	}

	today := startOfToday()

	switch s {
	case "today":
		return today, nil
	case "tomorrow":
		return today.AddDate(0, 0, 1), nil
	case "yesterday":
		return today.AddDate(0, 0, -1), nil
	}

	if strings.HasPrefix(s, "+") {
		if d, err := parseOffset(s, today); err == nil {
			return d, nil
		}
	}

	if wd, ok := weekdays[s]; ok {
		return nextWeekday(today, wd), nil
	}

	return time.Time{}, fmt.Errorf("invalid date %q (use YYYY-MM-DD, today, tomorrow, +3d, +2w, or a weekday)", s)
}

// parseTimePart parses a time of day in 24-hour (15:04) or am/pm (3pm,
// 3:30pm) form, returning the hour and minute.
func parseTimePart(s string) (int, int, error) {
	invalid := fmt.Errorf("invalid time %q (use HH:MM or e.g. 3pm)", s)

	if strings.HasSuffix(s, "am") || strings.HasSuffix(s, "pm") {
		pm := strings.HasSuffix(s, "pm")
		body := s[:len(s)-2]
		hh, mm, err := splitHourMinute(body)
		if err != nil || hh < 1 || hh > 12 || mm < 0 || mm > 59 {
			return 0, 0, invalid
		}
		if hh == 12 {
			hh = 0
		}
		if pm {
			hh += 12
		}
		return hh, mm, nil
	}

	hh, mm, err := splitHourMinute(s)
	if err != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, 0, invalid
	}
	return hh, mm, nil
}

// splitHourMinute parses "H", "HH", or "HH:MM" into hour and minute.
func splitHourMinute(s string) (int, int, error) {
	parts := strings.SplitN(s, ":", 2)
	hh, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	mm := 0
	if len(parts) == 2 {
		mm, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, 0, err
		}
	}
	return hh, mm, nil
}

// normalizeRepeat maps user input to a canonical repeat interval.
func normalizeRepeat(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "daily", "day", "d":
		return RepeatDaily, nil
	case "weekly", "week", "w":
		return RepeatWeekly, nil
	case "monthly", "month", "mo":
		return RepeatMonthly, nil
	case "yearly", "year", "annually", "y":
		return RepeatYearly, nil
	default:
		return "", fmt.Errorf("invalid repeat %q (use daily, weekly, monthly, or yearly)", s)
	}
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
