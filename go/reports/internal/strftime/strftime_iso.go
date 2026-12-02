package strftime

import (
	"strconv"
	"time"
)

// numeric describes a directive that renders one integer.
type numeric struct {
	width int  // natural width of the rendered number
	pad   byte // padding character used when no flag overrides it
	// bare marks the year-like directives (%Y %G %C): CPython pads them itself
	// only when the directive has no flag, and glibc never pads them when a
	// flag is present.
	bare  bool
	value func(time.Time) int
}

// numericFields maps each numeric directive letter to its description.
var numericFields = map[byte]numeric{
	'Y': {width: 4, pad: '0', bare: true, value: time.Time.Year},
	'y': {width: 2, pad: '0', value: func(t time.Time) int { return t.Year() % 100 }},
	'C': {width: 2, pad: '0', bare: true, value: func(t time.Time) int { return t.Year() / 100 }},
	'G': {width: 4, pad: '0', bare: true, value: isoYear},
	'g': {width: 2, pad: '0', value: func(t time.Time) int { return isoYear(t) % 100 }},
	'm': {width: 2, pad: '0', value: func(t time.Time) int { return int(t.Month()) }},
	'd': {width: 2, pad: '0', value: time.Time.Day},
	'e': {width: 2, pad: ' ', value: time.Time.Day},
	'H': {width: 2, pad: '0', value: time.Time.Hour},
	'I': {width: 2, pad: '0', value: func(t time.Time) int { return hour12(t.Hour()) }},
	'k': {width: 2, pad: ' ', value: time.Time.Hour},
	'l': {width: 2, pad: ' ', value: func(t time.Time) int { return hour12(t.Hour()) }},
	'M': {width: 2, pad: '0', value: time.Time.Minute},
	'S': {width: 2, pad: '0', value: time.Time.Second},
	'j': {width: 3, pad: '0', value: time.Time.YearDay},
	'U': {width: 2, pad: '0', value: weekSunday},
	'W': {width: 2, pad: '0', value: weekMonday},
	'V': {width: 2, pad: '0', value: isoWeek},
	'u': {width: 1, pad: '0', value: isoWeekday},
	'w': {width: 1, pad: '0', value: func(t time.Time) int { return int(t.Weekday()) }},
}

// render formats the directive's value honouring the flags in sp.
func (n numeric) render(t time.Time, sp spec) string {
	v := n.value(t)
	if n.bare && sp.any {
		return strconv.Itoa(v)
	}
	switch sp.pad {
	case '-':
		return strconv.Itoa(v)
	case '_':
		return padWith(v, n.width, ' ')
	case '0':
		return padWith(v, n.width, '0')
	}
	return padWith(v, n.width, n.pad)
}

// isoYear returns the ISO 8601 week-based year of t (%G).
func isoYear(t time.Time) int {
	y, _ := t.ISOWeek()
	return y
}

// isoWeek returns the ISO 8601 week number of t, 1 to 53 (%V).
func isoWeek(t time.Time) int {
	_, w := t.ISOWeek()
	return w
}

// isoWeekday returns the ISO 8601 weekday of t, Monday 1 to Sunday 7 (%u).
func isoWeekday(t time.Time) int {
	if d := int(t.Weekday()); d != 0 {
		return d
	}
	return 7
}

// weekSunday returns the week of the year with Sunday as the first day of the
// week; days before the first Sunday are in week 0 (%U).
func weekSunday(t time.Time) int {
	return (t.YearDay() - 1 + 7 - int(t.Weekday())) / 7
}

// weekMonday returns the week of the year with Monday as the first day of the
// week; days before the first Monday are in week 0 (%W).
func weekMonday(t time.Time) int {
	return (t.YearDay() - 1 + 7 - (int(t.Weekday())+6)%7) / 7
}
