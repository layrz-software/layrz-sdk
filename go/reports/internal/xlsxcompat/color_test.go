package xlsxcompat

import (
	"errors"
	"testing"
)

// TestUseBlack asserts values produced by layrz_sdk.helpers.color.use_black.
func TestUseBlack(t *testing.T) {
	tests := []struct {
		color   string
		want    bool
		wantErr bool
	}{
		{"#000000", false, false},
		{"#ffffff", true, false},
		{"#7f7f7f", false, false},
		{"#808080", true, false},
		{"#ff0000", false, false},
		{"#00ff00", true, false},
		{"#0000ff", false, false},
		{"#ABCDEF", true, false},
		{"#8f8f8f", true, false},
		{"#ff00ff00", false, false},
		{"#12345678", false, false},
		{"#1234567", false, false},
		{"#123456789a", false, false},
		{"#1f1f1f1f", false, false},
		{"#00#00#00", false, false},
		{"#+f+f+f", false, false},
		{"# f f f", false, false},
		{"#-1-1-1", false, false},
		{"#٣٣٣٣٣٣", false, false},
		{"#fff", false, true},
		{"#ff", false, true},
		{"#", false, true},
		{"ffffff", false, true},
		{"#0xff00", false, true},
		{"#ff_f00", false, true},
		{"#ffg000", false, true},
		{"#--f-f-f", false, true},
		{"#7f7f7fzz", false, true},
	}

	for _, tc := range tests {
		t.Run(tc.color, func(t *testing.T) {
			got, err := UseBlack(tc.color)
			if (err != nil) != tc.wantErr {
				t.Fatalf("UseBlack(%q) error = %v, wantErr %v", tc.color, err, tc.wantErr)
			}
			if tc.wantErr && !errors.Is(err, ErrInvalidColor) {
				t.Errorf("error %v does not wrap ErrInvalidColor", err)
			}
			if got != tc.want {
				t.Errorf("UseBlack(%q) = %v, want %v", tc.color, got, tc.want)
			}
		})
	}
}

// TestPyParseHex covers the Python int(s, 16) syntax beyond what colours reach.
func TestPyParseHex(t *testing.T) {
	good := map[string]int{
		"ff": 255, "FF": 255, "0": 0, " f": 15, "f ": 15, "-f": -15, "+f": 15,
		"0xff": 255, "0XfF": 255, "0x_f": 15, "f_f": 255, "1_0": 16,
		"٣": 3, "٥f": 95, "\U0001d7d9": 1,
	}
	for in, want := range good {
		got, err := pyParseHex(in)
		if err != nil || got != want {
			t.Errorf("pyParseHex(%q) = %d, %v; want %d", in, got, err, want)
		}
	}

	for _, in := range []string{"", " ", "0x", "_f", "f_", "f__f", "0x__f", "g", "-", "+-f", "½", "0x_"} {
		if got, err := pyParseHex(in); err == nil {
			t.Errorf("pyParseHex(%q) = %d, want an error", in, got)
		}
	}
}
