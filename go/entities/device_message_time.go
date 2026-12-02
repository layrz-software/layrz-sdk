package entities

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/helpers"
)

// maxUnixSeconds is the last second of year 9999, the upper bound of Python's datetime.
const maxUnixSeconds = 253402300799

// timeFromTimestamp converts a raw Unix-seconds JSON value into a UTC time the way Python's
// datetime.fromtimestamp followed by compose_uuid does. Only numbers are accepted: float and
// integer kinds and json.Number. Bool, string, null and every other type are rejected, as are
// NaN, infinities, negative instants and instants after year 9999.
func timeFromTimestamp(raw any) (time.Time, error) {
	var seconds float64
	switch v := raw.(type) {
	case json.Number:
		parsed, err := v.Float64()
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid number for timestamp: %w", err)
		}
		seconds = parsed
	default:
		f := toFloat64(raw)
		if f == nil {
			return time.Time{}, fmt.Errorf("invalid type for timestamp: %T", raw)
		}
		seconds = *f
	}

	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return time.Time{}, fmt.Errorf("invalid timestamp: %v", seconds)
	}

	// Same decomposition as CPython: split, round the microseconds half-to-even, carry.
	whole, frac := math.Modf(seconds)
	micros := math.RoundToEven(frac * 1e6)
	if micros >= 1e6 {
		micros -= 1e6
		whole++
	} else if micros < 0 {
		micros += 1e6
		whole--
	}
	if whole > maxUnixSeconds || whole < -62135596800 {
		return time.Time{}, fmt.Errorf("timestamp %v is outside year 1..9999", seconds)
	}

	t := time.Unix(int64(whole), int64(micros)*1000).UTC()
	if helpers.MillisFromTime(t) < 0 {
		return time.Time{}, fmt.Errorf("timestamp %v cannot be encoded as a UUIDv7", seconds)
	}
	return t, nil
}
