package api

import (
	"fmt"
	"strconv"
	"strings"
)

type TimeRule struct {
	TimeType    string
	FirstValue  []int
	SecondValue []int
}

func DayRule(day *TimeRule) error {
	if len(day.SecondValue) != 0 {
		return fmt.Errorf("incorrect repeat rule for %s: SecondValue must be empty", day.TimeType)
	}

	if len(day.FirstValue) == 0 {
		return fmt.Errorf("no days specified for day rule")
	}

	if len(day.FirstValue) != 1 {
		return fmt.Errorf("day rule expects exactly one value, got %d", len(day.FirstValue))
	}

	for _, days := range day.FirstValue {
		if days <= 0 || days > 400 {
			return fmt.Errorf("number of days %d is not correct (must be 1-400)", days)
		}
	}
	return nil
}

func WeekRule(week *TimeRule) error {
	if len(week.SecondValue) != 0 {
		return fmt.Errorf("incorrect repeat rule for %s: SecondValue must be empty", week.TimeType)
	}

	if len(week.FirstValue) == 0 {
		return fmt.Errorf("no weekdays specified for week rule")
	}

	for _, weeks := range week.FirstValue {
		if weeks <= 0 || weeks > 7 {
			return fmt.Errorf("weekday %d is not correct (must be 1-7)", weeks)
		}
	}
	return nil
}

func MonthRule(month *TimeRule) error {
	if len(month.FirstValue) == 0 {
		return fmt.Errorf("no days specified for month rule")
	}

	for _, monthDays := range month.FirstValue {
		if monthDays == 0 {
			return fmt.Errorf("day in month could not be %d", monthDays)
		}

		if monthDays > 0 && monthDays > 31 {
			return fmt.Errorf("%d exceeds max days in month (must be 1-31)", monthDays)
		}

		if monthDays < 0 && (monthDays < -2 || monthDays > -1) {
			return fmt.Errorf("negative day %d is not allowed (only -1 and -2 are supported)", monthDays)
		}

		if monthDays < -31 {
			return fmt.Errorf("%d exceeds max days in month (must be -31..-1)", monthDays)
		}
	}

	for _, months := range month.SecondValue {
		if months == 0 {
			return fmt.Errorf("month could not be %d", months)
		}
		if months < 1 || months > 12 {
			return fmt.Errorf("%d exceeds max month. expect between 1-12", months)
		}
	}
	return nil
}

func YearRule(year *TimeRule) error {
	if len(year.SecondValue) != 0 {
		return fmt.Errorf("incorrect repeat rule for %s: SecondValue must be empty", year.TimeType)
	}

	// Пустой FirstValue разрешён для простого "y"
	if len(year.FirstValue) == 0 {
		return nil
	}

	for _, years := range year.FirstValue {
		if years < 1 {
			return fmt.Errorf("year %d is invalid (must be > 0)", years)
		}
		if years > 9999 {
			return fmt.Errorf("year %d is out of range", years)
		}
	}
	return nil
}

func parseNumbers(s string) ([]int, error) {
	if s == "" {
		return []int{}, nil
	}

	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))

	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		num, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("invalid number '%s' at position %d: %w", part, i, err)
		}
		result = append(result, num)
	}

	return result, nil
}

func RuleParse(rule string) (*TimeRule, error) {
	ruleCheck := strings.Fields(rule)

	if len(ruleCheck) == 1 && strings.ToLower(ruleCheck[0]) == "y" {
		return &TimeRule{
			TimeType:    "y",
			FirstValue:  []int{},
			SecondValue: []int{},
		}, nil
	}

	if len(ruleCheck) > 3 || len(ruleCheck) < 2 {
		return nil, fmt.Errorf("invalid format: expected 2 or 3 parts, got %d", len(ruleCheck))
	}

	firstNumbers, err := parseNumbers(ruleCheck[1])
	if err != nil {
		return nil, fmt.Errorf("first value parsing error: %w", err)
	}

	var secondNumbers []int
	if len(ruleCheck) == 3 {
		secondNumbers, err = parseNumbers(ruleCheck[2])
		if err != nil {
			return nil, fmt.Errorf("second value parsing error: %w", err)
		}
	} else {
		secondNumbers = []int{}
	}

	ruleStruct := &TimeRule{
		TimeType:    strings.ToLower(ruleCheck[0]),
		FirstValue:  firstNumbers,
		SecondValue: secondNumbers,
	}

	switch ruleStruct.TimeType {
	case "d":
		err = DayRule(ruleStruct)
	case "w":
		err = WeekRule(ruleStruct)
	case "m":
		err = MonthRule(ruleStruct)
	case "y":
		err = YearRule(ruleStruct)
	default:
		err = fmt.Errorf("unknown repeat rule type: %s (expected: d, w, m, y)", ruleStruct.TimeType)
	}

	if err != nil {
		return nil, err
	}

	return ruleStruct, nil
}
