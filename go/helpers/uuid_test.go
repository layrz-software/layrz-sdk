package helpers

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

// vectors were produced by layrz_sdk 4.2.11 compose_uuid / extract_timestamp_from_uuidv7.
var composeVectors = []struct {
	name   string
	micros int64
	lower  string
	upper  string
	millis int64
}{
	{"fixture", 1700000000123456, "018bcfe5-687b-7000-8000-000000000000", "018bcfe5-687b-7fff-bfff-ffffffffffff", 1700000000123},
	{"epoch", 0, "00000000-0000-7000-8000-000000000000", "00000000-0000-7fff-bfff-ffffffffffff", 0},
	{"sub-ms rounding", 1000500, "00000000-03e8-7000-8000-000000000000", "00000000-03e8-7fff-bfff-ffffffffffff", 1000},
	{"truncates ms", 1700000000999900, "018bcfe5-6be7-7000-8000-000000000000", "018bcfe5-6be7-7fff-bfff-ffffffffffff", 1700000000999},
	{"half second", 1767225600500000, "019b76da-a9f4-7000-8000-000000000000", "019b76da-a9f4-7fff-bfff-ffffffffffff", 1767225600500},
	{"year 9999", 253402300799000000, "e677d21f-d818-7000-8000-000000000000", "e677d21f-d818-7fff-bfff-ffffffffffff", 253402300799000},
	{"2009", 1234567890987654, "011f71fb-082b-7000-8000-000000000000", "011f71fb-082b-7fff-bfff-ffffffffffff", 1234567890987},
}

func TestComposeUUIDv7(t *testing.T) {
	for _, tc := range composeVectors {
		t.Run(tc.name, func(t *testing.T) {
			ts := time.UnixMicro(tc.micros).UTC()
			if got := ComposeUUIDv7String(ts, BoundLower); got != tc.lower {
				t.Errorf("lower = %s, want %s", got, tc.lower)
			}
			if got := ComposeUUIDv7String(ts, BoundUpper); got != tc.upper {
				t.Errorf("upper = %s, want %s", got, tc.upper)
			}
			got, err := ExtractTimestampFromUUIDv7(tc.lower)
			if err != nil {
				t.Fatalf("extract: %v", err)
			}
			if got.UnixMilli() != tc.millis || got.Location() != time.UTC {
				t.Errorf("extract = %v (%d ms), want %d ms UTC", got, got.UnixMilli(), tc.millis)
			}
		})
	}
}

func TestExtractTimestampFromUUIDv7(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		millis  int64
		wantErr bool
	}{
		{"random bits", "018bcfe5-687b-7abc-bfed-123456789abc", 1700000000123, false},
		{"postgres to_uuidv7", "01890a5d-ac96-774b-bcce-b302099a8057", 1688096058518, false},
		{"postgres to_uuidv7 2", "0192e5a1-3c4d-7f00-9a12-0123456789ab", 1730429402189, false},
		{"urn form", "urn:uuid:018bcfe5-687b-7000-8000-000000000000", 1700000000123, false},
		{"uppercase", "018BCFE5-687B-7000-8000-000000000000", 1700000000123, false},
		{"uuid v4", "f47ac10b-58cc-4372-a567-0e02b2c3d479", 0, true},
		{"nil uuid", "00000000-0000-0000-0000-000000000000", 0, true},
		{"invalid string", "not-a-uuid", 0, true},
		{"empty", "", 0, true},
		{"beyond year 9999", "ffffffff-ffff-7fff-bfff-ffffffffffff", 0, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ExtractTimestampFromUUIDv7(tc.id)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && got.UnixMilli() != tc.millis {
				t.Errorf("ms = %d, want %d", got.UnixMilli(), tc.millis)
			}
		})
	}
}

func TestExtractTimestampFromUUIDNotV7(t *testing.T) {
	_, err := ExtractTimestampFromUUID(uuid.MustParse("f47ac10b-58cc-4372-a567-0e02b2c3d479"))
	if !errors.Is(err, ErrNotUUIDv7) {
		t.Fatalf("err = %v, want ErrNotUUIDv7", err)
	}
}

func TestRoundTrip(t *testing.T) {
	in := time.Date(2024, 5, 17, 13, 45, 12, 345_000_000, time.UTC)
	got, err := ExtractTimestampFromUUID(ComposeUUIDv7(in, BoundLower))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(in) {
		t.Errorf("round trip = %v, want %v", got, in)
	}
}
