package entities

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// numericText matches the strings the Python SensorMask validator converts into floats.
var numericText = regexp.MustCompile(`^-?\d+(?:\.\d+)?$`)

// SensorMask represents a mask for sensor data, indicating which sensors are active.
type SensorMask struct {
	// Icon replacement when this mask is applied.
	Icon *string `json:"icon"`
	// Text replacement when this mask is applied.
	Text *string `json:"text"`
	// Color replacement when this mask is applied.
	Color *string `json:"color"`
	// Value replacement when this mask is applied. After decoding it is an int64, a float64 or a
	// string; strings that look like a decimal number are converted to float64, like Python does.
	// Programmatic values may also be int, float32, float64, string or bool.
	Value *any `json:"value"`
}

// MarshalJSON writes every field (null when unset) and floats with Python repr formatting.
func (m SensorMask) MarshalJSON() ([]byte, error) {
	var value any
	if m.Value != nil {
		value = types.PyValue(*m.Value)
		if f, ok := (*m.Value).(float32); ok {
			value = types.PyFloat(f)
		}
	}
	return json.Marshal(struct {
		Icon  *string `json:"icon"`
		Text  *string `json:"text"`
		Color *string `json:"color"`
		Value any     `json:"value"`
	}{m.Icon, m.Text, m.Color, value})
}

// UnmarshalJSON decodes a mask keeping the int/float distinction of numeric values and turning
// numeric strings into floats.
func (m *SensorMask) UnmarshalJSON(data []byte) error {
	var aux struct {
		Icon  *string         `json:"icon"`
		Text  *string         `json:"text"`
		Color *string         `json:"color"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	out := SensorMask{Icon: aux.Icon, Text: aux.Text, Color: aux.Color}
	raw := bytes.TrimSpace(aux.Value)
	if len(raw) > 0 && !bytes.Equal(raw, []byte("null")) {
		var value any
		switch raw[0] {
		case '"':
			var text string
			if err := json.Unmarshal(raw, &text); err != nil {
				return err
			}
			value = text
			if numericText.MatchString(text) {
				if f, err := strconv.ParseFloat(text, 64); err == nil {
					value = f
				}
			}
		case 't', 'f':
			var flag bool
			if err := json.Unmarshal(raw, &flag); err != nil {
				return err
			}
			value = flag
		default:
			if strings.ContainsAny(string(raw), ".eE") {
				var f float64
				if err := json.Unmarshal(raw, &f); err != nil {
					return err
				}
				value = f
			} else {
				i, err := json.Number(raw).Int64()
				if err != nil {
					f, ferr := json.Number(raw).Float64()
					if ferr != nil {
						return ferr
					}
					value = f
				} else {
					value = i
				}
			}
		}
		out.Value = &value
	}
	*m = out
	return nil
}
