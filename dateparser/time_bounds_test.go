package dateparser

import (
	"testing"
	"time"
)

func TestStartOfDay(t *testing.T) {
	loc := time.FixedZone("UTC-7", -7*60*60)
	got := StartOfDay(time.Date(2026, 3, 15, 14, 30, 45, 123, loc))
	want := time.Date(2026, 3, 15, 0, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got.Location() != loc {
		t.Errorf("location = %v, want %v", got.Location(), loc)
	}
}

func TestEndOfDayIfMidnight(t *testing.T) {
	loc := time.FixedZone("UTC-7", -7*60*60)
	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{"midnight is bumped", time.Date(2026, 2, 12, 0, 0, 0, 0, loc), time.Date(2026, 2, 12, 23, 59, 59, 0, loc)},
		{"afternoon unchanged", time.Date(2026, 2, 12, 14, 30, 0, 0, loc), time.Date(2026, 2, 12, 14, 30, 0, 0, loc)},
		{"1am unchanged", time.Date(2026, 2, 12, 1, 0, 0, 0, loc), time.Date(2026, 2, 12, 1, 0, 0, 0, loc)},
		{"one minute past unchanged", time.Date(2026, 2, 12, 0, 1, 0, 0, loc), time.Date(2026, 2, 12, 0, 1, 0, 0, loc)},
		{"one second past unchanged", time.Date(2026, 2, 12, 0, 0, 1, 0, loc), time.Date(2026, 2, 12, 0, 0, 1, 0, loc)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EndOfDayIfMidnight(tt.in)
			if !got.Equal(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			if got.Location() != loc {
				t.Errorf("location = %v, want %v", got.Location(), loc)
			}
		})
	}
}
