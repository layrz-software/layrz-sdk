package types

import (
	"encoding/json"
	"time"
)

// Duration is a custom wrapper around time.Duration to handle JSON marshalling/unmarshalling in seconds.
// Useful to keep precision in multi-language environments.
type Duration time.Duration

// MarshalJSON writes the duration as float seconds with Python repr formatting ("0.0", "1.5").
func (d Duration) MarshalJSON() ([]byte, error) {
	seconds := float64(d) / float64(time.Second)
	return PyFloat(seconds).MarshalJSON()
}

func (d *Duration) UnmarshalJSON(data []byte) error {
	var seconds float64
	if err := json.Unmarshal(data, &seconds); err != nil {
		return err
	}
	*d = Duration(time.Duration(seconds * float64(time.Second)))
	return nil
}
