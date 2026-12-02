package entities

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// jsonKind classifies a raw JSON value the way Python's type checks distinguish it.
type jsonKind int

const (
	kindMissing jsonKind = iota
	kindNull
	kindBool
	kindInt
	kindFloat
	kindString
	kindOther
)

// classifyJSON returns the kind of a raw JSON value. Numbers with a fraction or exponent are
// floats, exactly like Python's json module; an absent value is kindMissing.
func classifyJSON(raw json.RawMessage) jsonKind {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return kindMissing
	}
	switch c := raw[0]; {
	case c == 'n':
		return kindNull
	case c == 't' || c == 'f':
		return kindBool
	case c == '"':
		return kindString
	case c == '-' || (c >= '0' && c <= '9'):
		if isIntegralLiteral(string(raw)) {
			return kindInt
		}
		return kindFloat
	}
	return kindOther
}

// errIntRequired is returned when a flexible integer field is absent or of an unsupported type.
var errIntRequired = errors.New("expected an integer or a numeric string")

// parseHexInt parses a base-16 string like Python's int(value, 16): surrounding whitespace, an
// optional sign and an optional 0x prefix are accepted.
func parseHexInt(text string) (int, error) {
	s := strings.TrimSpace(text)
	sign := ""
	if strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") {
		sign, s = s[:1], s[1:]
	}
	if len(s) > 2 && (s[:2] == "0x" || s[:2] == "0X") {
		s = s[2:]
	}
	v, err := strconv.ParseInt(sign+s, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid hexadecimal value %q", text)
	}
	return int(v), nil
}

// parseDecimalInt parses a decimal string like Python's int(value).
func parseDecimalInt(text string) (int, error) {
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid decimal value %q", text)
	}
	return int(v), nil
}

// decodeFlexInt decodes an integer field that Python accepts as int (bool included, since bool is
// an int subclass) or as a string parsed with the given base (10 or 16). Floats, null, a missing
// value and any other JSON type are rejected.
func decodeFlexInt(raw json.RawMessage, base int) (int, error) {
	switch classifyJSON(raw) {
	case kindInt:
		v, err := strconv.ParseInt(string(bytes.TrimSpace(raw)), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("integer out of range: %w", err)
		}
		return int(v), nil
	case kindBool:
		if bytes.TrimSpace(raw)[0] == 't' {
			return 1, nil
		}
		return 0, nil
	case kindString:
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return 0, err
		}
		if base == 16 {
			return parseHexInt(text)
		}
		return parseDecimalInt(text)
	}
	return 0, errIntRequired
}
