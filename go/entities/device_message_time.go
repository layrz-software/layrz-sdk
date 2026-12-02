package entities

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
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
	if uuidMillis(t) < 0 {
		return time.Time{}, fmt.Errorf("timestamp %v cannot be encoded as a UUIDv7", seconds)
	}
	return t, nil
}

// uuidMillis reproduces compose_uuid's int(ts.timestamp() * 1000), including its float rounding.
func uuidMillis(t time.Time) int64 {
	return int64(float64(t.UnixMicro()) / 1e6 * 1000)
}

// uuidV7FromTime builds a UUIDv7 with the given timestamp encoded in the first 48 bits and every
// other bit zeroed except version and variant, like Python's compose_uuid(bound='lower').
func uuidV7FromTime(t time.Time) uuid.UUID {
	var u uuid.UUID
	msec := uint64(uuidMillis(t))
	binary.BigEndian.PutUint16(u[0:2], uint16(msec>>32))
	binary.BigEndian.PutUint32(u[2:6], uint32(msec))
	u[6] = (u[6] & 0x0f) | 0x70
	u[8] = (u[8] & 0x3f) | 0x80
	return u
}
