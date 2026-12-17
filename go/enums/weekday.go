package enums

// Weekday is the representation of the days of the week.
// This week starts on Sunday. The wire values are the three-letter codes Python and Dart use
// ("MON", "TUE", ..., "SUN").
type Weekday string

const (
	// WeekdaySunday represents Sunday. Index 0
	WeekdaySunday Weekday = "SUN"
	// WeekdayMonday represents Monday. Index 1
	WeekdayMonday Weekday = "MON"
	// WeekdayTuesday represents Tuesday. Index 2
	WeekdayTuesday Weekday = "TUE"
	// WeekdayWednesday represents Wednesday. Index 3
	WeekdayWednesday Weekday = "WED"
	// WeekdayThursday represents Thursday. Index 4
	WeekdayThursday Weekday = "THU"
	// WeekdayFriday represents Friday. Index 5
	WeekdayFriday Weekday = "FRI"
	// WeekdaySaturday represents Saturday. Index 6
	WeekdaySaturday Weekday = "SAT"
)
