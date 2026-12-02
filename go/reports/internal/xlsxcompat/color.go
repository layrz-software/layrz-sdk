package xlsxcompat

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// ErrInvalidColor is returned by UseBlack when the colour cannot be parsed the
// way Python's layrz_sdk.helpers.color.convert_to_rgba parses it.
var ErrInvalidColor = errors.New("invalid color")

// UseBlack reports whether black text reads well on the given background
// colour, mirroring layrz_sdk.helpers.color.use_black.
//
// The colour must start with "#". Every "#" is then removed. With exactly six
// remaining code points they are the R, G and B pairs; otherwise four pairs
// (RGBA) are parsed from the first eight code points, so "#fff" is invalid and
// the alpha pair is validated although it is not used. Each pair is parsed
// like Python's int(pair, 16), which also tolerates surrounding whitespace, a
// sign and a "0x" prefix. The decision is 1 - (0.299 R + 0.587 G + 0.114 B) /
// 255 < 0.5, strictly. An invalid colour returns an error wrapping
// ErrInvalidColor, where Python raises ValueError.
func UseBlack(color string) (bool, error) {
	if !strings.HasPrefix(color, "#") {
		return false, fmt.Errorf("%w: must start with #", ErrInvalidColor)
	}

	digits := []rune(strings.ReplaceAll(color, "#", ""))
	pairs := 4
	if len(digits) == 6 {
		pairs = 3
	}

	var rgb [4]int
	for i := range pairs {
		v, err := pyParseHex(runeSlice(digits, i*2, i*2+2))
		if err != nil {
			return false, fmt.Errorf("%w: %q: %w", ErrInvalidColor, color, err)
		}
		rgb[i] = v
	}

	// float64 conversions forbid fused multiply-add so the result is the same
	// on every architecture and equals Python's.
	lum := float64(0.299*float64(rgb[0])) + float64(0.587*float64(rgb[1])) + float64(0.114*float64(rgb[2]))
	a := 1 - lum/255

	return a < 0.5, nil
}

// runeSlice returns s[from:to] clamped to the length of s, like a Python slice.
func runeSlice(s []rune, from, to int) string {
	from = min(from, len(s))
	to = min(to, len(s))

	return string(s[from:to])
}

// pyParseHex parses s the way Python's int(s, 16) does: surrounding whitespace
// is ignored, an optional sign and an optional "0x"/"0X" prefix are accepted,
// single underscores are allowed between digits, and Unicode decimal digits
// count as their numeric value.
func pyParseHex(s string) (int, error) {
	s = strings.TrimFunc(s, unicode.IsSpace)
	if s == "" {
		return 0, errors.New("empty number")
	}

	rs := []rune(s)
	neg := false
	switch rs[0] {
	case '-':
		neg = true
		rs = rs[1:]
	case '+':
		rs = rs[1:]
	}

	if len(rs) >= 2 && rs[0] == '0' && (rs[1] == 'x' || rs[1] == 'X') {
		rs = rs[2:]
		// A prefix may be followed by one underscore: int("0x_f", 16) == 15.
		if len(rs) > 0 && rs[0] == '_' {
			rs = rs[1:]
		}
	}

	if len(rs) == 0 {
		return 0, errors.New("no digits")
	}

	value := 0
	prevUnderscore := true // forbids a leading underscore
	for _, r := range rs {
		if r == '_' {
			if prevUnderscore {
				return 0, errors.New("misplaced underscore")
			}
			prevUnderscore = true

			continue
		}

		d, ok := hexDigitValue(r)
		if !ok {
			return 0, fmt.Errorf("invalid digit %q", r)
		}
		value = value*16 + d
		prevUnderscore = false
	}
	if prevUnderscore {
		return 0, errors.New("trailing underscore")
	}

	if neg {
		value = -value
	}

	return value, nil
}

// hexDigitValue returns the value of r as a base-16 digit. ASCII hex digits
// are handled directly; any other Unicode decimal digit (category Nd) maps to
// its position inside its run of ten, as Python's int() does.
func hexDigitValue(r rune) (int, bool) {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0'), true
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10, true
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10, true
	case r < unicode.MaxASCII || !unicode.Is(unicode.Nd, r):
		return 0, false
	}

	// Nd characters come in contiguous runs of ten starting at digit zero.
	start := r
	for unicode.Is(unicode.Nd, start-1) {
		start--
	}

	return int(r-start) % 10, true
}
