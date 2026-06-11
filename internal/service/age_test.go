package service

import (
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name string
		dob  time.Time
		now  time.Time
		want int
	}{
		{
			name: "birthday earlier this year",
			dob:  date(1990, time.May, 10),
			now:  date(2025, time.June, 11),
			want: 35,
		},
		{
			name: "birthday is today",
			dob:  date(1990, time.May, 10),
			now:  date(2025, time.May, 10),
			want: 35,
		},
		{
			name: "birthday later this year",
			dob:  date(1990, time.May, 10),
			now:  date(2025, time.March, 1),
			want: 34,
		},
		{
			name: "day before birthday",
			dob:  date(1990, time.May, 10),
			now:  date(2025, time.May, 9),
			want: 34,
		},
		{
			name: "born today",
			dob:  date(2025, time.June, 11),
			now:  date(2025, time.June, 11),
			want: 0,
		},
		{
			name: "leap day birthday, Feb 28 of non-leap year",
			dob:  date(2000, time.February, 29),
			now:  date(2025, time.February, 28),
			want: 24,
		},
		{
			name: "leap day birthday, Mar 1 of non-leap year",
			dob:  date(2000, time.February, 29),
			now:  date(2025, time.March, 1),
			want: 25,
		},
		{
			name: "leap day birthday on leap day",
			dob:  date(2000, time.February, 29),
			now:  date(2024, time.February, 29),
			want: 24,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalculateAge(tt.dob, tt.now); got != tt.want {
				t.Errorf("CalculateAge(%v, %v) = %d, want %d", tt.dob, tt.now, got, tt.want)
			}
		})
	}
}
