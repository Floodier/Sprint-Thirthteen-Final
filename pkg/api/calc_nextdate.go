package api

import (
	"fmt"
	"slices"
	"time"
)

const DateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	startDate, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid start date: %w", err)
	}

	rule, err := RuleParse(repeat)
	if err != nil {
		return "", fmt.Errorf("invalid repeat rule: %w", err)
	}

	switch rule.TimeType {
	case "d":
		return calcNextDay(now, startDate, rule)
	case "w":
		return calcNextWeek(now, startDate, rule)
	case "m":
		return calcNextMonth(now, startDate, rule)
	case "y":
		return calcNextYear(now, startDate, rule)
	default:
		return "", fmt.Errorf("unsupported rule type: %s", rule.TimeType)
	}
}

func calcNextDay(now time.Time, startDate time.Time, rule *TimeRule) (string, error) {
	interval := rule.FirstValue[0]
	date := startDate

	for {
		date = date.AddDate(0, 0, interval)
		if date.After(now) {
			return date.Format(DateFormat), nil
		}
	}
}

func calcNextWeek(now time.Time, startDate time.Time, rule *TimeRule) (string, error) {
	date := startDate

	for {
		if date.After(now) {
			weekday := int(date.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			if slices.Contains(rule.FirstValue, weekday) {
				return date.Format(DateFormat), nil
			}
		}
		date = date.AddDate(0, 0, 1)
	}
}

func calcNextMonth(now time.Time, startDate time.Time, rule *TimeRule) (string, error) {
	date := startDate

	for {
		if date.After(now) {
			month := int(date.Month())
			day := date.Day()

			monthOk := len(rule.SecondValue) == 0 || slices.Contains(rule.SecondValue, month)

			if monthOk {
				for _, d := range rule.FirstValue {
					targetDay := d
					if d < 0 {
						lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
						targetDay = lastDay + d + 1
					}
					if day == targetDay {
						return date.Format(DateFormat), nil
					}
				}
			}
		}
		date = date.AddDate(0, 0, 1)
	}
}

func calcNextYear(now time.Time, startDate time.Time, rule *TimeRule) (string, error) {

	if len(rule.FirstValue) > 0 {
		for _, year := range rule.FirstValue {
			if year <= now.Year() {
				continue
			}
			candidate := time.Date(year, startDate.Month(), startDate.Day(), 0, 0, 0, 0, time.UTC)
			if candidate.Month() != startDate.Month() {
				candidate = time.Date(year, startDate.Month()+1, 1, 0, 0, 0, 0, time.UTC)
			}
			if candidate.After(now) {
				return candidate.Format(DateFormat), nil
			}
		}
		return "", fmt.Errorf("no matching year found")
	}

	date := startDate

	if date.After(now) {
		date = date.AddDate(1, 0, 0)
		return date.Format(DateFormat), nil
	}

	for {
		if date.After(now) {
			return date.Format(DateFormat), nil
		}
		date = date.AddDate(1, 0, 0)
	}
}
