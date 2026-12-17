package types

import (
	"strings"
	"time"
)

// Time is a time of day. Its JSON form is the ISO 8601 text Python's datetime.time writes:
// "HH:MM:SS", plus ".ffffff" (six digits) when the microseconds are not zero.
type Time time.Time

// MarshalJSON writes the time of day like Python's time.isoformat().
func (t Time) MarshalJSON() ([]byte, error) {
	layout := "15:04:05"
	if time.Time(t).Nanosecond()/1000 != 0 {
		layout = "15:04:05.000000"
	}
	return []byte(`"` + time.Time(t).Format(layout) + `"`), nil
}

// UnmarshalJSON accepts "HH:MM", "HH:MM:SS" and "HH:MM:SS.fraction".
func (t *Time) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	if s == "null" {
		return nil
	}

	var (
		parsed time.Time
		err    error
	)
	for _, layout := range []string{"15:04:05.999999999", "15:04:05", "15:04"} {
		if parsed, err = time.Parse(layout, s); err == nil {
			break
		}
	}
	if err != nil {
		return err
	}

	*t = Time(parsed)
	return nil
}
