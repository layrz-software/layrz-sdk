package lcl

import (
	"strconv"
	"strings"
	"time"
)

// fmtSpec is one parsed %-directive.
type fmtSpec struct {
	flag  byte
	width int
	conv  byte
	colon int
}

const (
	flagNone  = 0
	flagNoPad = '-'
	flagSpace = '_'
	flagZero  = '0'
	flagUpper = '^'
	flagSwap  = '#'
)

// strftime formats a time like CPython's datetime.strftime with the C locale on glibc: %f, %z and %Z are handled
// by Python itself, everything else follows glibc (including the - _ 0 ^ # flags and field widths). Unknown
// directives are copied verbatim.
func strftime(format string, t time.Time) string {
	var b strings.Builder
	for i := 0; i < len(format); {
		if format[i] != '%' {
			b.WriteByte(format[i])
			i++
			continue
		}
		spec, next, ok := parseSpec(format, i)
		if !ok {
			b.WriteString(format[i:next])
			i = next
			continue
		}
		b.WriteString(renderSpec(spec, t))
		i = next
	}
	return b.String()
}

// parseSpec parses the directive starting at format[start] == '%'. When it is not a known directive the raw text
// that must be echoed is format[start:next].
func parseSpec(format string, start int) (fmtSpec, int, bool) {
	i := start + 1
	spec := fmtSpec{}
	for i < len(format) && strings.IndexByte("-_0^#", format[i]) >= 0 {
		spec.flag = format[i]
		i++
	}
	width := 0
	hasWidth := false
	for i < len(format) && format[i] >= '0' && format[i] <= '9' {
		width = width*10 + int(format[i]-'0')
		hasWidth = true
		i++
	}
	if hasWidth {
		spec.width = width
	}
	for i < len(format) && format[i] == ':' {
		spec.colon++
		i++
	}
	if i < len(format) && (format[i] == 'E' || format[i] == 'O') && i+1 < len(format) {
		i++
	}
	if i >= len(format) {
		return spec, len(format), false
	}
	spec.conv = format[i]
	if !knownConv(spec) {
		return spec, i + 1, false
	}
	return spec, i + 1, true
}

func knownConv(s fmtSpec) bool {
	if s.colon > 0 {
		return s.conv == 'z' && s.colon == 1
	}
	return strings.IndexByte("aAbBhcCdDeFgGHIjklmMnpPrRsStTuUVwWxXyYzZf%", s.conv) >= 0
}

var (
	weekdayNames = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	monthNames   = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September",
		"October", "November", "December"}
)

// numField formats an integer field with glibc padding rules.
func numField(spec fmtSpec, v, defWidth int, defPad byte) string {
	s := strconv.Itoa(v)
	width := defWidth
	if spec.width > 0 {
		width = spec.width
	}
	pad := defPad
	switch spec.flag {
	case flagNoPad:
		if spec.width == 0 {
			return s
		}
		pad = ' '
	case flagSpace:
		pad = ' '
	case flagZero:
		pad = '0'
	}
	if len(s) >= width {
		return s
	}
	return strings.Repeat(string(pad), width-len(s)) + s
}

// textField applies width and case flags to a name or composite directive.
func textField(spec fmtSpec, s string) string {
	switch spec.flag {
	case flagUpper, flagSwap:
		s = strings.ToUpper(s)
	}
	if spec.width > len(s) && spec.flag != flagNoPad {
		pad := byte(' ')
		if spec.flag == flagZero {
			pad = '0'
		}
		s = strings.Repeat(string(pad), spec.width-len(s)) + s
	}
	return s
}

func renderSpec(spec fmtSpec, t time.Time) string {
	if spec.colon > 0 || spec.conv == 'z' {
		return textField(spec, formatOffset(t, spec.colon))
	}
	if s, ok := renderName(spec, t); ok {
		return s
	}
	if s, ok := renderComposite(spec, t); ok {
		return s
	}
	return renderNumber(spec, t)
}

func renderName(spec fmtSpec, t time.Time) (string, bool) {
	switch spec.conv {
	case 'a':
		return textField(spec, weekdayNames[t.Weekday()][:3]), true
	case 'A':
		return textField(spec, weekdayNames[t.Weekday()]), true
	case 'b', 'h':
		return textField(spec, monthNames[t.Month()-1][:3]), true
	case 'B':
		return textField(spec, monthNames[t.Month()-1]), true
	case 'p':
		s := "AM"
		if t.Hour() >= 12 {
			s = "PM"
		}
		if spec.flag == flagSwap {
			s = strings.ToLower(s)
			spec.flag = flagNone
		}
		return textField(spec, s), true
	case 'P':
		s := "am"
		if t.Hour() >= 12 {
			s = "pm"
		}
		return textField(spec, s), true
	case 'Z':
		name, _ := t.Zone()
		if spec.flag == flagSwap {
			name = strings.ToLower(name)
			spec.flag = flagNone
		}
		return textField(spec, name), true
	case 'n':
		return "\n", true
	case 't':
		return "\t", true
	case '%':
		return "%", true
	case 'f':
		return numField(fmtSpec{width: spec.width}, t.Nanosecond()/1000, 6, '0'), true
	}
	return "", false
}

func renderComposite(spec fmtSpec, t time.Time) (string, bool) {
	var layout string
	switch spec.conv {
	case 'c':
		layout = "%a %b %e %H:%M:%S %Y"
	case 'D', 'x':
		layout = "%m/%d/%y"
	case 'F':
		layout = "%Y-%m-%d"
	case 'r':
		layout = "%I:%M:%S %p"
	case 'R':
		layout = "%H:%M"
	case 'T', 'X':
		layout = "%H:%M:%S"
	default:
		return "", false
	}
	return textField(spec, strftime(layout, t)), true
}

func renderNumber(spec fmtSpec, t time.Time) string {
	hour12 := t.Hour() % 12
	if hour12 == 0 {
		hour12 = 12
	}
	yday := t.YearDay() - 1
	wday := int(t.Weekday())
	isoYear, isoWeek := t.ISOWeek()
	switch spec.conv {
	case 'C':
		return numField(spec, t.Year()/100, 2, '0')
	case 'd':
		return numField(spec, t.Day(), 2, '0')
	case 'e':
		return numField(spec, t.Day(), 2, ' ')
	case 'g':
		return numField(spec, isoYear%100, 2, '0')
	case 'G':
		return numField(spec, isoYear, 4, '0')
	case 'H':
		return numField(spec, t.Hour(), 2, '0')
	case 'I':
		return numField(spec, hour12, 2, '0')
	case 'j':
		return numField(spec, yday+1, 3, '0')
	case 'k':
		return numField(spec, t.Hour(), 2, ' ')
	case 'l':
		return numField(spec, hour12, 2, ' ')
	case 'm':
		return numField(spec, int(t.Month()), 2, '0')
	case 'M':
		return numField(spec, t.Minute(), 2, '0')
	case 's':
		return numField(spec, int(t.Unix()), 1, '0')
	case 'S':
		return numField(spec, t.Second(), 2, '0')
	case 'u':
		return numField(spec, (wday+6)%7+1, 1, '0')
	case 'U':
		return numField(spec, (yday+7-wday)/7, 2, '0')
	case 'V':
		return numField(spec, isoWeek, 2, '0')
	case 'w':
		return numField(spec, wday, 1, '0')
	case 'W':
		return numField(spec, (yday+7-(wday+6)%7)/7, 2, '0')
	case 'y':
		return numField(spec, t.Year()%100, 2, '0')
	}
	return numField(spec, t.Year(), 4, '0') // 'Y'
}

// formatOffset renders the UTC offset like %z (colons == 0) or %:z, %::z and %:::z.
func formatOffset(t time.Time, colons int) string {
	_, off := t.Zone()
	sign := byte('+')
	if off < 0 {
		sign, off = '-', -off
	}
	h, m, s := off/3600, off/60%60, off%60
	two := func(n int) string { return numField(fmtSpec{}, n, 2, '0') }
	switch colons {
	case 0:
		out := string(sign) + two(h) + two(m)
		if s != 0 {
			out += two(s)
		}
		return out
	case 1:
		out := string(sign) + two(h) + ":" + two(m)
		if s != 0 {
			out += ":" + two(s)
		}
		return out
	case 2:
		return string(sign) + two(h) + ":" + two(m) + ":" + two(s)
	}
	out := string(sign) + two(h)
	if m != 0 || s != 0 {
		out += ":" + two(m)
	}
	if s != 0 {
		out += ":" + two(s)
	}
	return out
}
