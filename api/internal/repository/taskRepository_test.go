package repository

import (
	"testing"
	"time"
)

func TestMonthRangeUsesKST(t *testing.T) {
	tests := []struct {
		name string
		at   string
		want bool // 2027년 1월에 포함되는지
	}{
		{"1일 00:00", "2027-01-01T00:00:00+09:00", true},
		{"1일 08:00 (UTC로는 전년도 12월)", "2027-01-01T08:00:00+09:00", true},
		{"31일 23:59", "2027-01-31T23:59:59+09:00", true},
		{"전달 마지막 순간", "2026-12-31T23:59:59+09:00", false},
		{"다음 달 1일 08:00 (UTC로는 1월)", "2027-02-01T08:00:00+09:00", false},
	}
	start, end := monthRange(2027, 1)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			at, err := time.Parse(time.RFC3339, tt.at)
			if err != nil {
				t.Fatal(err)
			}
			if got := !at.Before(start) && at.Before(end); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMonthRangeCrossesYear(t *testing.T) {
	_, end := monthRange(2026, 12)
	if want := time.Date(2027, 1, 1, 0, 0, 0, 0, kst); !end.Equal(want) {
		t.Fatalf("end = %v, want %v", end, want)
	}
}
