package strftime

import (
	"testing"
	"time"
)

// zone builds an unnamed fixed-offset location from a signed hour, minute and
// second count; every non-zero component must carry the same sign.
func zone(h, m, s int) *time.Location {
	return time.FixedZone("", h*3600+m*60+s)
}

// TestFormat checks Format against strings produced by CPython 3.14.
func TestFormat(t *testing.T) {
	tests := []struct {
		name    string
		t       time.Time
		pattern string
		want    string
	}{
		{"default pattern", time.Date(2024, 3, 9, 10, 5, 7, 5000000, time.UTC), "%Y-%m-%d %H:%M:%S.%f", "2024-03-09 10:05:07.005000"},
		{"literal percent", time.Date(2024, 3, 9, 10, 5, 7, 5000000, time.UTC), "%%Y|a%%", "%Y|a%"},
		{"year 1", time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC), "%Y|%y|%j", "0001|01|001"},
		{"year 5", time.Date(5, 1, 2, 3, 4, 5, 6000, time.UTC), "%Y|%y|%j", "0005|05|002"},
		{"year 99", time.Date(99, 1, 2, 3, 4, 5, 6000, time.UTC), "%Y|%y|%j", "0099|99|002"},
		{"year 999", time.Date(999, 1, 2, 3, 4, 5, 6000, time.UTC), "%Y|%y|%j", "0999|99|002"},
		{"year 1000", time.Date(1000, 1, 2, 3, 4, 5, 6000, time.UTC), "%Y|%y|%j", "1000|00|002"},
		{"year 2024", time.Date(2024, 1, 2, 3, 4, 5, 6000, time.UTC), "%Y|%y|%j", "2024|24|002"},
		{"noon", time.Date(2024, 12, 31, 12, 0, 0, 0, time.UTC), "%I|%p|%j|%a", "12|PM|366|Tue"},
		{"midnight", time.Date(2021, 12, 31, 0, 0, 0, 0, time.UTC), "%I %p|%j|%a %b", "12 AM|365|Fri Dec"},
		{"11 am", time.Date(2020, 1, 1, 11, 59, 59, 0, time.UTC), "%I %p|%j", "11 AM|001"},
		{"1 pm", time.Date(2024, 2, 29, 13, 0, 0, 0, time.UTC), "%I|%p|%j|%H", "01|PM|060|13"},
		{"names", time.Date(2024, 7, 4, 0, 0, 0, 0, time.UTC), "%a %A %b %B", "Thu Thursday Jul July"},
		{"negative offset", time.Date(2024, 3, 9, 0, 7, 5, 123000, zone(-5, -30, 0)), "%z|%I|%p|%f|%a|%A|%b|%B|%j", "-0530|12|AM|000123|Sat|Saturday|Mar|March|069"},
		{"positive offset", time.Date(2023, 12, 31, 23, 59, 59, 999999000, zone(5, 45, 0)), "%z|%I|%p|%j|%f|%A|%d/%m/%y", "+0545|11|PM|365|999999|Sunday|31/12/23"},
		{"offset with seconds", time.Date(2024, 3, 9, 0, 7, 5, 0, zone(5, 30, 30)), "%z", "+053030"},
		{"whole hour offset", time.Date(2024, 3, 9, 0, 7, 5, 0, zone(-3, 0, 0)), "%z", "-0300"},
		{"utc zone name", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), "%z %Z", "+0000 UTC"},
		{"unnamed negative zone", time.Date(2024, 1, 1, 0, 0, 0, 0, zone(-5, -30, 0)), "%Z|%z", "UTC-05:30|-0530"},
		{"unnamed positive zone", time.Date(2024, 1, 1, 0, 0, 0, 0, zone(5, 45, 0)), "%Z|%z", "UTC+05:45|+0545"},
		{"unnamed whole hour zone", time.Date(2024, 1, 1, 0, 0, 0, 0, zone(-3, 0, 0)), "%Z|%z", "UTC-03:00|-0300"},
		{"unnamed zone with seconds", time.Date(2024, 1, 1, 0, 0, 0, 0, zone(5, 30, 30)), "%Z|%z", "UTC+05:30:30|+053030"},
		{"unnamed negative seconds only", time.Date(2024, 1, 1, 0, 0, 0, 0, zone(0, 0, -45)), "%Z|%z", "UTC-00:00:45|-000045"},
		{"unnamed zero offset", time.Date(2024, 1, 1, 0, 0, 0, 0, zone(0, 0, 0)), "%Z|%z", "UTC|+0000"},
		{"numeric fallback name", time.Date(2024, 1, 1, 0, 0, 0, 0, time.FixedZone("-0530", -19800)), "%Z", "UTC-05:30"},
		{"named zone", time.Date(2024, 1, 1, 0, 0, 0, 0, time.FixedZone("CST", -6*3600)), "%Z", "CST"},
		{"empty pattern", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), "", ""},
		{"plain text", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), "report", "report"},
		{"non-ascii text", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), "año %Y", "año 2024"},
		{"microseconds truncate", time.Date(2024, 1, 1, 0, 0, 0, 1999, time.UTC), "%f", "000001"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Format(tc.t, tc.pattern)
			if err != nil {
				t.Fatalf("Format(%q) error: %v", tc.pattern, err)
			}
			if got != tc.want {
				t.Errorf("Format(%q) = %q, want %q", tc.pattern, got, tc.want)
			}
		})
	}
}

// TestFormatRFC3339Zones checks that offsets parsed from RFC 3339 strings,
// which Go leaves unnamed, render like CPython's timezone objects.
func TestFormatRFC3339Zones(t *testing.T) {
	tests := []struct{ in, want string }{
		{"2024-01-01T00:00:00Z", "UTC|+0000"},
		{"2024-01-01T00:00:00+00:00", "UTC|+0000"},
		{"2024-01-01T00:00:00-05:30", "UTC-05:30|-0530"},
		{"2024-01-01T00:00:00+05:45", "UTC+05:45|+0545"},
		{"2024-01-01T00:00:00-03:00", "UTC-03:00|-0300"},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			parsed, err := time.Parse(time.RFC3339, tc.in)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Format(parsed, "%Z|%z")
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("Format(%s) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
