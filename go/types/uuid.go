package types

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/layrz-software/layrz-sdk/go/v4/helpers"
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

// Time returns the UTC time embedded in a UUIDv7, with millisecond precision. It returns
// helpers.ErrNotUUIDv7 for any other version.
func (u Uuid) Time() (time.Time, error) {
	return helpers.ExtractTimestampFromUUID(uuid.UUID(u))
}

// TimestampFromV7 extracts the timestamp from a UUIDv7.
// Returns nil if the UUID is not version 7.
func (u Uuid) TimestampFromV7() *time.Time {
	t, err := u.Time()
	if err != nil {
		return nil
	}
	return &t
}
