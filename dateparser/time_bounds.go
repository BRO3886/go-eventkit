package dateparser

import "time"

// StartOfDay returns t at 00:00:00 in t's location.
func StartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// EndOfDayIfMidnight bumps a midnight time to 23:59:59 on the same date, in
// t's location, so that an end date of "feb 12" means "through the end of
// Feb 12" rather than "up to the start of Feb 12". Any time with a non-zero
// hour, minute or second is returned unchanged.
func EndOfDayIfMidnight(t time.Time) time.Time {
	if t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 {
		return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, t.Location())
	}
	return t
}
