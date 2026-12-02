// Package helpers holds small utilities shared by the SDK, mirroring python/layrz_sdk/helpers.
package helpers

import (
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// maxUnixMillis is the last millisecond of year 9999, the upper bound of Python's datetime.
const maxUnixMillis = 253402300799999

// ErrNotUUIDv7 is returned when a timestamp is requested from a UUID that is not version 7.
var ErrNotUUIDv7 = errors.New("cannot extract timestamp from non-UUIDv7")

// Bound selects how the non-timestamp bits of a composed UUIDv7 are filled.
type Bound string

const (
	// BoundLower zeroes every random bit, giving the smallest UUIDv7 for a millisecond.
	BoundLower Bound = "lower"
	// BoundUpper sets every random bit, giving the largest UUIDv7 for a millisecond.
	BoundUpper Bound = "upper"
)

// MillisFromTime returns the Unix milliseconds of t exactly like Python's
// int(ts.timestamp() * 1000), including its float rounding.
func MillisFromTime(t time.Time) int64 {
	return int64(float64(t.UnixMicro()) / 1e6 * 1000)
}

// ComposeUUIDv7 converts t to a UUIDv7 like Python's compose_uuid: the 48-bit Unix millisecond
// timestamp (masked to 48 bits), version 7 and variant 10, with the remaining 74 bits zero
// (BoundLower) or one (BoundUpper). Any other bound behaves as BoundLower.
func ComposeUUIDv7(t time.Time, bound Bound) uuid.UUID {
	var u uuid.UUID
	ms := uint64(MillisFromTime(t)) & 0xFFFFFFFFFFFF
	binary.BigEndian.PutUint16(u[0:2], uint16(ms>>32))
	binary.BigEndian.PutUint32(u[2:6], uint32(ms))
	u[6] = 0x70
	u[8] = 0x80
	if bound == BoundUpper {
		u[6] |= 0x0f
		u[7] = 0xff
		u[8] |= 0x3f
		for i := 9; i < 16; i++ {
			u[i] = 0xff
		}
	}
	return u
}

// ComposeUUIDv7String is ComposeUUIDv7 rendered in canonical string form.
func ComposeUUIDv7String(t time.Time, bound Bound) string {
	return ComposeUUIDv7(t, bound).String()
}

// ExtractTimestampFromUUID returns the UTC time encoded in the top 48 bits of a UUIDv7, with
// millisecond precision like Python's extract_timestamp_from_uuidv7. It returns ErrNotUUIDv7
// for any other version and an error beyond year 9999, where Python raises too.
func ExtractTimestampFromUUID(id uuid.UUID) (time.Time, error) {
	if id.Version() != 7 {
		return time.Time{}, ErrNotUUIDv7
	}
	ms := uint64(binary.BigEndian.Uint16(id[0:2]))<<32 | uint64(binary.BigEndian.Uint32(id[2:6]))
	if ms > maxUnixMillis {
		return time.Time{}, fmt.Errorf("timestamp %d ms is after year 9999", ms)
	}
	return time.UnixMilli(int64(ms)).UTC(), nil
}

// ExtractTimestampFromUUIDv7 parses id (any form github.com/google/uuid accepts) and returns its
// embedded UTC time. It returns an error if id is not a UUID or not version 7.
func ExtractTimestampFromUUIDv7(id string) (time.Time, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid uuid %q: %w", id, err)
	}
	return ExtractTimestampFromUUID(parsed)
}
