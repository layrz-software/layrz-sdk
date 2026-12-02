package enums

import (
	"encoding/json"
	"fmt"
	"strings"
)

// TextAlignment represents horizontal text alignment options. Values serialize in lowercase, matching the Python SDK.
// Decoding is case-insensitive so legacy uppercase payloads still load.
type TextAlignment string

const (
	// TextAlignmentLeft indicates left-aligned text.
	TextAlignmentLeft TextAlignment = "left"
	// TextAlignmentCenter indicates center-aligned text.
	TextAlignmentCenter TextAlignment = "center"
	// TextAlignmentRight indicates right-aligned text.
	TextAlignmentRight TextAlignment = "right"
	// TextAlignmentJustify indicates justified text.
	TextAlignmentJustify TextAlignment = "justify"
)

// parseTextAlignment normalizes s to a known TextAlignment, ignoring case. It returns an error for unknown values.
func parseTextAlignment(s string) (TextAlignment, error) {
	switch v := TextAlignment(strings.ToLower(s)); v {
	case TextAlignmentLeft, TextAlignmentCenter, TextAlignmentRight, TextAlignmentJustify:
		return v, nil
	default:
		return "", fmt.Errorf("invalid TextAlignment %q", s)
	}
}

// UnmarshalText implements encoding.TextUnmarshaler. It accepts any letter case and rejects unknown values.
func (a *TextAlignment) UnmarshalText(text []byte) error {
	v, err := parseTextAlignment(string(text))
	if err != nil {
		return err
	}

	*a = v
	return nil
}

// UnmarshalJSON implements json.Unmarshaler. It accepts any letter case and rejects unknown values.
func (a *TextAlignment) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("decoding TextAlignment: %w", err)
	}

	return a.UnmarshalText([]byte(s))
}
