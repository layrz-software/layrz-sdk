package types

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Uuid is a UUID that marshals to and from a quoted JSON string.
type Uuid uuid.UUID

// UnmarshalJSON implements the json.Unmarshaler interface.
// The JSON value must be a quoted UUID string.
func (u *Uuid) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("uuid must be a JSON string: %w", err)
	}

	libUUID, err := uuid.Parse(text)
	if err != nil {
		return fmt.Errorf("invalid uuid %q: %w", text, err)
	}

	*u = Uuid(libUUID)
	return nil
}

// MarshalJSON implements the json.Marshaler interface.
func (u Uuid) MarshalJSON() ([]byte, error) {
	libUUID := uuid.UUID(u)
	text, err := libUUID.MarshalText()
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(text)+2)
	out[0] = '"'
	copy(out[1:], text)
	out[len(out)-1] = '"'
	return out, nil
}

// TimestampFromV7 extracts the timestamp from a UUIDv7.
// Returns nil if the UUID is not version 7.
func (u Uuid) TimestampFromV7() *time.Time {
	libUUID := uuid.UUID(u)
	if libUUID.Version() != 7 {
		return nil
	}

	// UUIDv7: first 48 bits are Unix timestamp in milliseconds
	msec := int64(binary.BigEndian.Uint16(libUUID[0:2]))<<32 |
		int64(binary.BigEndian.Uint32(libUUID[2:6]))

	t := time.UnixMilli(msec).UTC()
	return &t
}
