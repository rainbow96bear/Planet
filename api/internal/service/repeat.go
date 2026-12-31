package service

import (
	"errors"
	"planet/internal/dto"
	"slices"
	"time"
)

var (
	ErrRepeatTooLong = errors.New("반복은 시작하는 날부터 1년까지 등록할 수 있습니다")
	ErrRepeatEmpty   = errors.New("종료일까지 반복할 날이 없습니다")
)

// occurrences는 반복할 날마다의 시작 시각을 순서대로 구한다. 날짜와 요일은 한국 시간을 따른다.
func occurrences(start time.Time, repeat *dto.EventRepeat) ([]time.Time, error) {
	start = start.In(kst)
	until, err := time.ParseInLocation(time.DateOnly, repeat.Until, kst)
	if err != nil {
		return nil, err
	}
	end := until.AddDate(0, 0, 1) // 마지막 날을 포함한다
	if until.After(start.AddDate(1, 0, 0)) {
		return nil, ErrRepeatTooLong
	}

	weekdays := repeat.Weekdays
	if len(weekdays) == 0 {
		weekdays = []time.Weekday{start.Weekday()}
	}

	var result []time.Time
	for i := 0; ; i++ {
		day := start.AddDate(0, 0, i)
		if repeat.Freq == "monthly" {
			day = addMonths(start, i)
		}
		if !day.Before(end) {
			break
		}
		if repeat.Freq == "weekly" && !slices.Contains(weekdays, day.Weekday()) {
			continue
		}
		result = append(result, day)
	}
	if len(result) == 0 {
		return nil, ErrRepeatEmpty
	}
	return result, nil
}

// addMonths는 n달 뒤의 같은 날을 구한다. 31일처럼 그달에 없는 날이면 말일로 맞춘다.
// AddDate만 쓰면 1월 31일의 한 달 뒤가 3월 3일이 된다.
func addMonths(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month(), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location()).AddDate(0, n, 0)
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), lastDay)-1)
}
