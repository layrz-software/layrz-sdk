// Package strftime formats a time.Time using Python strftime patterns, so
// date cells render exactly as CPython 3.14 renders them on Linux (glibc)
// under the default C locale.
//
// Supported directives:
//
//	%Y %y %C %G %g %m %d %e %k %H %I %l %M %S %f %j %U %W %V %u %w
//	%a %A %b %B %h %p %P %z %Z
//	%T %R %r %F %D %c %x %X
//	%n %t %%
//
// Supported flags, written between the percent sign and the directive letter
// (for example %-d, %_H, %0e, %^a):
//
//	"-"  no padding (numeric directives)
//	"_"  pad with spaces (numeric directives)
//	"0"  pad with zeros (numeric directives)
//	"^"  uppercase (%a %A %b %B %h; a no-op on the other flaggable directives)
//
// Flags are accepted only on %Y %y %C %G %g %m %d %e %k %H %I %l %M %S %j %U
// %W %V %u %w %a %A %b %B %h %p %P. %k and %l pad with spaces by default, like
// %e, and %P ignores every flag. Several flags may be combined; among -, _ and 0
// the last one wins, as in glibc.
//
// Anything else returns ErrUnsupportedDirective instead of a guess: the
// directives %s %+ %E* %O*, the flags # and field widths, any flag
// on %f %z %Z %T %R %r %F %D %c %x %X %n %t %%, unknown letters, and a pattern
// ending in a lone percent sign. CPython on glibc may render some of those,
// but their output is either locale-dependent, depends on the host time zone
// or is not worth emulating, so they fail loudly rather than differ silently.
//
// Month and weekday names are always English.
package strftime

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrUnsupportedDirective is wrapped by the error returned from Format when
// the pattern contains a directive or flag outside the supported set or ends
// with a lone percent sign.
var ErrUnsupportedDirective = errors.New("strftime: unsupported directive")

// spec carries the flags parsed in front of a directive letter.
type spec struct {
	pad   byte // '-', '_' or '0' (the last one written); zero when none was given
	upper bool // the ^ flag
	any   bool // true when at least one flag was written
}

// apply records one flag character.
func (s *spec) apply(c byte) {
	s.any = true
	if c == '^' {
		s.upper = true
		return
	}
	s.pad = c
}

// isFlag reports whether c is one of the supported flag characters.
func isFlag(c byte) bool {
	return c == '-' || c == '_' || c == '0' || c == '^'
}

// Format renders t according to the Python strftime pattern. The time is
// formatted in its own location, with no conversion, like datetime.strftime.
// The package documentation lists the supported directives and flags.
//
// %z renders the UTC offset as +HHMM, or +HHMMSS when it has a seconds
// component. %Z renders the zone abbreviation; when the zone is unnamed (an
// empty name, or the numeric fallback such as "-0530" that Go uses for
// offsets parsed from RFC 3339 or built with time.FixedZone("", off)) it
// renders what CPython renders for datetime.timezone: "UTC" for a zero
// offset, otherwise "UTC+HH:MM" or "UTC+HH:MM:SS" with the offset's sign.
//
// %Y, %G and %F zero-pad the year to four digits and %c does not pad it, as
// CPython does; %Y, %G and %C lose their padding when any flag is present.
func Format(t time.Time, pattern string) (string, error) {
	var b strings.Builder
	b.Grow(len(pattern) + 8)

	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		if c != '%' {
			b.WriteByte(c)
			continue
		}
		start := i
		var sp spec
		for i++; i < len(pattern) && isFlag(pattern[i]); i++ {
			sp.apply(pattern[i])
		}
		if i >= len(pattern) {
			return "", fmt.Errorf("%w: trailing %q", ErrUnsupportedDirective, pattern[start:])
		}
		out, ok := directive(t, pattern[i], sp)
		if !ok {
			return "", fmt.Errorf("%w: %q", ErrUnsupportedDirective, pattern[start:i+1])
		}
		b.WriteString(out)
	}

	return b.String(), nil
}

// directive renders a single directive letter with its flags, reporting false
// when the combination is not supported.
func directive(t time.Time, c byte, sp spec) (string, bool) {
	if n, ok := numericFields[c]; ok {
		return n.render(t, sp), true
	}
	if out, ok := nameDirective(t, c, sp); ok {
		return out, true
	}
	if sp.any {
		return "", false
	}
	return plainDirective(t, c)
}

// nameDirective renders the textual directives %a %A %b %B %h %p and %P. The ^
// flag uppercases the names; every other flag leaves them untouched, matching
// glibc. %P is always lowercase.
func nameDirective(t time.Time, c byte, sp spec) (string, bool) {
	var s string
	switch c {
	case 'a':
		s = t.Weekday().String()[:3]
	case 'A':
		s = t.Weekday().String()
	case 'b', 'h':
		s = t.Month().String()[:3]
	case 'B':
		s = t.Month().String()
	case 'p':
		return ampm(t), true
	case 'P':
		if t.Hour() < 12 {
			return "am", true
		}
		return "pm", true
	default:
		return "", false
	}
	if sp.upper {
		s = strings.ToUpper(s)
	}
	return s, true
}

// plainDirective renders the directives that accept no flags.
func plainDirective(t time.Time, c byte) (string, bool) {
	switch c {
	case 'f':
		return pad(t.Nanosecond()/1000, 6), true
	case 'z':
		return offset(t), true
	case 'Z':
		return zoneName(t), true
	case '%':
		return "%", true
	case 'n':
		return "\n", true
	case 't':
		return "\t", true
	}
	return composite(t, c)
}

// composite renders the directives that expand to a fixed combination of
// others, in the C locale.
func composite(t time.Time, c byte) (string, bool) {
	hms := pad(t.Hour(), 2) + ":" + pad(t.Minute(), 2) + ":" + pad(t.Second(), 2)
	mdy := pad(int(t.Month()), 2) + "/" + pad(t.Day(), 2) + "/" + pad(t.Year()%100, 2)
	switch c {
	case 'T', 'X':
		return hms, true
	case 'r':
		return pad(hour12(t.Hour()), 2) + ":" + pad(t.Minute(), 2) + ":" + pad(t.Second(), 2) + " " + ampm(t), true
	case 'R':
		return pad(t.Hour(), 2) + ":" + pad(t.Minute(), 2), true
	case 'F':
		return pad(t.Year(), 4) + "-" + pad(int(t.Month()), 2) + "-" + pad(t.Day(), 2), true
	case 'D', 'x':
		return mdy, true
	case 'c':
		// glibc does not pad the year inside %c, so year 5 renders as "5".
		return t.Weekday().String()[:3] + " " + t.Month().String()[:3] + " " +
			padWith(t.Day(), 2, ' ') + " " + hms + " " + strconv.Itoa(t.Year()), true
	}
	return "", false
}

// ampm returns "AM" before noon and "PM" otherwise.
func ampm(t time.Time) string {
	if t.Hour() < 12 {
		return "AM"
	}
	return "PM"
}

// hour12 converts a 24-hour clock value to the 12-hour clock (0 and 12 map to 12).
func hour12(h int) int {
	h %= 12
	if h == 0 {
		return 12
	}
	return h
}

// pad renders n zero-padded to at least width digits.
func pad(n, width int) string {
	return padWith(n, width, '0')
}

// padWith renders n left-padded with fill to at least width characters.
func padWith(n, width int, fill byte) string {
	s := strconv.Itoa(n)
	if len(s) >= width {
		return s
	}
	return strings.Repeat(string(fill), width-len(s)) + s
}

// offset renders the UTC offset as ±HHMM, or ±HHMMSS when the offset has a
// seconds component, matching CPython's %z.
func offset(t time.Time) string {
	_, secs := t.Zone()
	sign := "+"
	if secs < 0 {
		sign = "-"
		secs = -secs
	}
	out := sign + pad(secs/3600, 2) + pad(secs%3600/60, 2)
	if s := secs % 60; s != 0 {
		out += pad(s, 2)
	}
	return out
}

// zoneName renders %Z. Named zones keep their abbreviation; unnamed zones use
// CPython's timezone.tzname form (UTC, UTC+HH:MM, UTC+HH:MM:SS).
func zoneName(t time.Time) string {
	name, secs := t.Zone()
	if name != "" && name[0] != '+' && name[0] != '-' {
		return name
	}
	if secs == 0 {
		return "UTC"
	}
	sign := "+"
	if secs < 0 {
		sign = "-"
		secs = -secs
	}
	out := "UTC" + sign + pad(secs/3600, 2) + ":" + pad(secs%3600/60, 2)
	if s := secs % 60; s != 0 {
		out += ":" + pad(s, 2)
	}
	return out
}
