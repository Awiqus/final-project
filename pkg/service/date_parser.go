package service

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

var (
	ErrorRepetitionRuleIsIncorrect = errors.New("rule for repetition is incorrect")
	ErrorFormatOfDstartIsIncorrect = errors.New("incorrect dstart format")
	ErrorRuleForRepetitionIsEmpty  = errors.New("rule for repetition is empty")
)

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if len(repeat) == 0 {
		return "", ErrorRuleForRepetitionIsEmpty
	}

	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", ErrorFormatOfDstartIsIncorrect
	}

	dataFromRepeat := strings.Split(repeat, " ")
	if len(dataFromRepeat) == 0 {
		return "", ErrorRepetitionRuleIsIncorrect
	}

	switch dataFromRepeat[0] {
	case "d":
		if len(dataFromRepeat) != 2 {
			return "", ErrorRepetitionRuleIsIncorrect
		}
		days, err := strconv.Atoi(dataFromRepeat[1])
		if err != nil || days < 1 || days > 400 {
			return "", ErrorRepetitionRuleIsIncorrect
		}
		for {
			date = date.AddDate(0, 0, days)
			if date.After(now) {
				break
			}
		}
		return date.Format("20060102"), nil

	case "y":
		if len(dataFromRepeat) != 1 {
			return "", ErrorRepetitionRuleIsIncorrect
		}
		for {
			date = date.AddDate(1, 0, 0)
			if date.After(now) {
				break
			}
		}
		return date.Format("20060102"), nil

	default:
		return "", errors.New("repetition rule is unsupported")
	}
}
