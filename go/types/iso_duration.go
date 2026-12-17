package types

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// IsoDuration is a time.Duration whose JSON form is the ISO 8601 duration string pydantic writes
// for a timedelta that has no custom serializer ("PT1M", "PT5M0.5S", "P1DT1H", "-PT1S").
//
// Unmarshalling accepts that same string, a JSON number of seconds, or an "HH:MM:SS" string.
type IsoDuration time.Duration

// MarshalJSON writes the duration in pydantic's ISO 8601 format.
func (d IsoDuration) MarshalJSON() ([]byte, error) {
	return json.Marshal(FormatIsoDuration(time.Duration(d)))
}

// UnmarshalJSON parses a number of seconds, an ISO 8601 duration or an HH:MM:SS string.
func (d *IsoDuration) UnmarshalJSON(data []byte) error {
	var seconds float64
	if err := json.Unmarshal(data, &seconds); err == nil {
		*d = IsoDuration(time.Duration(seconds * float64(time.Second)))
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("duration must be a number or a string: %w", err)
	}
	parsed, err := ParseIsoDuration(text)
	if err != nil {
		return err
	}
	*d = IsoDuration(parsed)
	return nil
}

// FormatIsoDuration renders d like pydantic serializes a timedelta in JSON mode: days, hours,
// minutes and seconds (with up to six fractional digits), zero as "PT0S", negatives with a
// leading minus sign.
func FormatIsoDuration(d time.Duration) string {
	if d == 0 {
		return "PT0S"
	}
	sign := ""
	if d < 0 {
		sign = "-"
		d = -d
	}
	micros := int64(d / time.Microsecond)
	days := micros / (86400 * 1_000_000)
	micros %= 86400 * 1_000_000
	hours := micros / (3600 * 1_000_000)
	micros %= 3600 * 1_000_000
	minutes := micros / (60 * 1_000_000)
	micros %= 60 * 1_000_000
	seconds := micros / 1_000_000
	frac := micros % 1_000_000

	var b strings.Builder
	b.WriteString(sign)
	b.WriteString("P")
	if days > 0 {
		b.WriteString(strconv.FormatInt(days, 10) + "D")
	}
	if hours == 0 && minutes == 0 && seconds == 0 && frac == 0 {
		return b.String()
	}
	b.WriteString("T")
	if hours > 0 {
		b.WriteString(strconv.FormatInt(hours, 10) + "H")
	}
	if minutes > 0 {
		b.WriteString(strconv.FormatInt(minutes, 10) + "M")
	}
	if seconds > 0 || frac > 0 {
		b.WriteString(strconv.FormatInt(seconds, 10))
		if frac > 0 {
			b.WriteString("." + strings.TrimRight(fmt.Sprintf("%06d", frac), "0"))
		}
		b.WriteString("S")
	}
	return b.String()
}

// ParseIsoDuration parses an ISO 8601 duration (PnWnDTnHnMnS, optional leading sign) or an
// HH:MM:SS[.ffffff] string.
func ParseIsoDuration(text string) (time.Duration, error) {
	s := strings.TrimSpace(text)
	negative := false
	if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	var total time.Duration
	if strings.HasPrefix(s, "P") || strings.HasPrefix(s, "p") {
		var err error
		total, err = parseIsoBody(strings.ToUpper(s[1:]))
		if err != nil {
			return 0, fmt.Errorf("invalid duration %q: %w", text, err)
		}
	} else {
		parts := strings.Split(s, ":")
		if len(parts) != 3 {
			return 0, fmt.Errorf("invalid duration %q", text)
		}
		h, errH := strconv.ParseInt(parts[0], 10, 64)
		m, errM := strconv.ParseInt(parts[1], 10, 64)
		sec, errS := strconv.ParseFloat(parts[2], 64)
		if errH != nil || errM != nil || errS != nil {
			return 0, fmt.Errorf("invalid duration %q", text)
		}
		total = time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(sec*float64(time.Second))
	}
	if negative {
		total = -total
	}
	return total, nil
}

// parseIsoBody parses the part of an ISO 8601 duration after the leading P.
func parseIsoBody(body string) (time.Duration, error) {
	var total time.Duration
	inTime := false
	number := ""
	if body == "" {
		return 0, fmt.Errorf("empty duration")
	}
	for _, r := range body {
		switch {
		case r == 'T':
			inTime = true
		case (r >= '0' && r <= '9') || r == '.' || r == ',':
			if r == ',' {
				r = '.'
			}
			number += string(r)
		default:
			value, err := strconv.ParseFloat(number, 64)
			if err != nil {
				return 0, fmt.Errorf("bad number %q", number)
			}
			number = ""
			unit, ok := map[bool]map[rune]time.Duration{
				false: {'W': 7 * 24 * time.Hour, 'D': 24 * time.Hour},
				true:  {'H': time.Hour, 'M': time.Minute, 'S': time.Second},
			}[inTime][r]
			if !ok {
				return 0, fmt.Errorf("unexpected unit %q", string(r))
			}
			total += time.Duration(value * float64(unit))
		}
	}
	if number != "" {
		return 0, fmt.Errorf("trailing number %q", number)
	}
	return total, nil
}
