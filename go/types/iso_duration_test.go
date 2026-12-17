package types

import (
	"encoding/json"
	"testing"
	"time"
)

func TestIsoDurationFormat(t *testing.T) {
	t.Log("Running tests for IsoDuration formatting (pydantic timedelta JSON)")
	cases := map[time.Duration]string{
		0:                                    "PT0S",
		time.Second:                          "PT1S",
		time.Minute:                          "PT1M",
		time.Hour:                            "PT1H",
		24 * time.Hour:                       "P1D",
		24*time.Hour + time.Second:           "P1DT1S",
		24*time.Hour + time.Hour:             "P1DT1H",
		5*time.Minute + 500*time.Millisecond: "PT5M0.5S",
		time.Microsecond:                     "PT0.000001S",
		-time.Second:                         "-PT1S",
		2*24*time.Hour + 3*time.Hour + 4*time.Minute + 5*time.Second + 6*time.Millisecond: "P2DT3H4M5.006S",
	}
	for d, want := range cases {
		if got := FormatIsoDuration(d); got != want {
			t.Errorf("FormatIsoDuration(%v) = %s, want %s", d, got, want)
		}
	}
}

func TestIsoDurationUnmarshal(t *testing.T) {
	t.Log("Running tests for IsoDuration decoding")
	cases := map[string]time.Duration{
		`"PT5M0.5S"`: 5*time.Minute + 500*time.Millisecond,
		`"P1DT1H"`:   25 * time.Hour,
		`"00:05:00"`: 5 * time.Minute,
		`300.5`:      300*time.Second + 500*time.Millisecond,
		`"-PT1S"`:    -time.Second,
		`"P1W"`:      7 * 24 * time.Hour,
		`"PT1.5S"`:   1500 * time.Millisecond,
	}
	for input, want := range cases {
		var d IsoDuration
		if err := json.Unmarshal([]byte(input), &d); err != nil {
			t.Errorf("%s: %v", input, err)
			continue
		}
		if time.Duration(d) != want {
			t.Errorf("%s = %v, want %v", input, time.Duration(d), want)
		}
	}
	var d IsoDuration
	if err := json.Unmarshal([]byte(`"nonsense"`), &d); err == nil {
		t.Error("expected an error for an invalid duration")
	}
}
