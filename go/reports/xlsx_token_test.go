package reports

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// tokenNamedInt, tokenNamedStr and tokenNamedBool exercise the reflect fallback of convertRawToken.
type (
	tokenNamedInt  int
	tokenNamedStr  string
	tokenNamedBool bool
	tokenNamedFlt  float32
)

// tokenWant is the expectation of one convertRawToken case. Zero fields are not checked, except kind and widthText.
type tokenWant struct {
	kind      valueKind
	text      string
	number    float64
	boolean   bool
	formula   string
	array     bool
	dynamic   bool
	widthText string
}

func TestConvertRawTokenDispatch(t *testing.T) {
	t.Parallel()

	i7 := 7
	var nilInt *int
	nilTime := (*time.Time)(nil)
	utc := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		content any
		want    tokenWant
	}{
		{"nil is blank", nil, tokenWant{kind: valueBlank, widthText: "None"}},
		{"nil pointer is blank", nilInt, tokenWant{kind: valueBlank, widthText: "None"}},
		{"nil time pointer is blank", nilTime, tokenWant{kind: valueBlank, widthText: "None"}},
		{"true", true, tokenWant{kind: valueBool, boolean: true, widthText: "True"}},
		{"false", false, tokenWant{kind: valueBool, widthText: "False"}},
		{"named bool", tokenNamedBool(true), tokenWant{kind: valueBool, boolean: true, widthText: "True"}},
		{"int", 42, tokenWant{kind: valueNumber, number: 42, widthText: "42"}},
		{"int64", int64(-3), tokenWant{kind: valueNumber, number: -3, widthText: "-3"}},
		{"uint8", uint8(200), tokenWant{kind: valueNumber, number: 200, widthText: "200"}},
		{"float64", 1.5, tokenWant{kind: valueNumber, number: 1.5, widthText: "1.5"}},
		{"integral float keeps .0 in the width text", 3.0, tokenWant{kind: valueNumber, number: 3, widthText: "3.0"}},
		{"float32", float32(0.5), tokenWant{kind: valueNumber, number: 0.5, widthText: "0.5"}},
		{"named int", tokenNamedInt(9), tokenWant{kind: valueNumber, number: 9, widthText: "9"}},
		{"named float32", tokenNamedFlt(0.25), tokenWant{kind: valueNumber, number: 0.25, widthText: "0.25"}},
		{"pointer to int", &i7, tokenWant{kind: valueNumber, number: 7, widthText: "7"}},
		{"json integer", json.Number("42"), tokenWant{kind: valueNumber, number: 42, widthText: "42"}},
		{"json float", json.Number("1e-05"), tokenWant{kind: valueNumber, number: 1e-05, widthText: "1e-05"}},
		{"empty string is blank", "", tokenWant{kind: valueBlank, widthText: ""}},
		{"named string", tokenNamedStr("hello"), tokenWant{kind: valueString, text: "hello", widthText: "hello"}},
		{"plain string", "v", tokenWant{kind: valueString, text: "v", widthText: "v"}},
		{"colon without a scheme", "a:b", tokenWant{kind: valueString, text: "a:b", widthText: "a:b"}},
		{"upper-case scheme is a string", "HTTP://upper.com", tokenWant{kind: valueString, text: "HTTP://upper.com", widthText: "HTTP://upper.com"}},
		{"formula", "=1+1", tokenWant{kind: valueFormula, formula: "1+1", widthText: "=1+1"}},
		{"formula with a dotted name", "=STDEV.S(A1:A2)", tokenWant{kind: valueFormula, formula: "STDEV.S(A1:A2)", widthText: "=STDEV.S(A1:A2)"}},
		{"array formula", "{=SUM(A1:A2)}", tokenWant{kind: valueFormula, formula: "SUM(A1:A2)", array: true, widthText: "{=SUM(A1:A2)}"}},
		{
			"dynamic formula gets the future-function prefix",
			"=SORT(A1:A9)",
			tokenWant{kind: valueFormula, formula: "_xlfn._xlws.SORT(A1:A9)", array: true, dynamic: true, widthText: "=SORT(A1:A9)"},
		},
		{
			"time at UTC is its date serial",
			utc,
			tokenWant{kind: valueNumber, number: 36526, widthText: "2000-01-01 00:00:00"},
		},
		{
			"time with microseconds measures like a naive datetime",
			time.Date(2000, time.January, 1, 0, 0, 0, 123456000, time.UTC),
			tokenWant{kind: valueNumber, number: 36526 + 0.123456/86400, widthText: "2000-01-01 00:00:00.123456"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := convertRawToken(tc.content)
			if err != nil {
				t.Fatalf("convertRawToken(%#v) error: %v", tc.content, err)
			}

			tokenCheck(t, got, tc.want)
		})
	}
}

// tokenCheck compares the fields that a tokenWant declares.
func tokenCheck(t *testing.T, got cellValue, want tokenWant) {
	t.Helper()

	if got.kind != want.kind {
		t.Fatalf("kind = %d, want %d (value %+v)", got.kind, want.kind, got)
	}

	if got.widthText != want.widthText {
		t.Errorf("widthText = %q, want %q", got.widthText, want.widthText)
	}

	if got.text != want.text {
		t.Errorf("text = %q, want %q", got.text, want.text)
	}

	if got.number != want.number {
		t.Errorf("number = %v, want %v", got.number, want.number)
	}

	if got.boolean != want.boolean {
		t.Errorf("boolean = %v, want %v", got.boolean, want.boolean)
	}

	if got.formula.Text != want.formula || got.formula.Array != want.array || got.formula.Dynamic != want.dynamic {
		t.Errorf("formula = %+v, want text %q array %v dynamic %v", got.formula, want.formula, want.array, want.dynamic)
	}
}

func TestConvertRawTokenURLs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		token string
		want  xlsxcompat.URL
		text  string
	}{
		{
			"http with a space is escaped",
			"http://x.com/a b",
			xlsxcompat.URL{Target: "http://x.com/a%20b", Text: "http://x.com/a b"},
			"http://x.com/a b",
		},
		{
			"fragment becomes the anchor",
			"https://x.com/p#frag",
			xlsxcompat.URL{Target: "https://x.com/p", Anchor: "frag", Text: "https://x.com/p#frag"},
			"https://x.com/p#frag",
		},
		{
			"mailto drops its scheme from the text",
			"mailto:a@b.c",
			xlsxcompat.URL{Target: "mailto:a@b.c", Text: "a@b.c"},
			"a@b.c",
		},
		{
			"internal is a workbook location",
			"internal:Sheet1!A1",
			xlsxcompat.URL{Type: xlsxcompat.LinkLocation, Target: "Sheet1!A1", Text: "Sheet1!A1"},
			"Sheet1!A1",
		},
		{
			"ftp",
			"ftp://f.org",
			xlsxcompat.URL{Target: "ftp://f.org", Text: "ftp://f.org"},
			"ftp://f.org",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := convertRawToken(tc.token)
			if err != nil {
				t.Fatalf("convertRawToken(%q) error: %v", tc.token, err)
			}

			if got.kind != valueURL {
				t.Fatalf("kind = %d, want valueURL", got.kind)
			}

			if got.url != tc.want {
				t.Errorf("url = %+v, want %+v", got.url, tc.want)
			}

			if got.text != tc.text {
				t.Errorf("text = %q, want %q", got.text, tc.text)
			}

			if got.widthText != tc.token {
				t.Errorf("widthText = %q, want the whole token %q", got.widthText, tc.token)
			}
		})
	}
}

func TestConvertRawTokenURLTooLong(t *testing.T) {
	t.Parallel()

	token := "http://x.com/" + strings.Repeat("a", 2100-len("http://x.com/"))

	got, err := convertRawToken(token)
	if err != nil {
		t.Fatalf("convertRawToken error: %v", err)
	}

	if got.kind != valueEmpty {
		t.Fatalf("kind = %d, want valueEmpty", got.kind)
	}

	if got.text == "" {
		t.Error("the warning text is empty")
	}

	if strings.Contains(got.text, token) {
		t.Error("the warning must not echo the whole URL")
	}

	if len(got.widthText) != 2100 {
		t.Errorf("widthText length = %d, want 2100 (an ignored URL still widens its column)", len(got.widthText))
	}

	// The limit applies to the part after the first "#" as well.
	if got, _ = convertRawToken("http://x.com/#" + strings.Repeat("b", 2080)); got.kind != valueEmpty {
		t.Errorf("long anchor: kind = %d, want valueEmpty", got.kind)
	}

	// Exactly at the limit the link is still written.
	if got, _ = convertRawToken("http://x.com/" + strings.Repeat("c", 2079-len("http://x.com/"))); got.kind != valueURL {
		t.Errorf("link of 2079 units: kind = %d, want valueURL", got.kind)
	}
}

func TestConvertRawTokenErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content any
	}{
		{"NaN", math.NaN()},
		{"positive infinity", math.Inf(1)},
		{"negative infinity", math.Inf(-1)},
		{"float32 infinity", float32(math.Inf(1))},
		{"json number out of range", json.Number("1e999")},
		{"json number that is not a number", json.Number("abc")},
		{"slice", []int{1}},
		{"map", map[string]any{"a": 1}},
		{"struct", struct{}{}},
		{"channel", make(chan int)},
		{"file link without a path", "file://"},
		{"external link without a target", "external:"},
		{"time with an offset", time.Date(2024, 1, 1, 0, 0, 0, 0, time.FixedZone("x", 2*3600))},
		{"time pointer with an offset", tokenPtr(time.Date(2024, 1, 1, 0, 0, 0, 0, time.FixedZone("x", -3600)))},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := convertRawToken(tc.content)
			if err == nil {
				t.Fatalf("convertRawToken(%#v) returned no error", tc.content)
			}

			if !errors.Is(err, ErrCellConversion) {
				t.Errorf("error %v does not wrap ErrCellConversion", err)
			}
		})
	}
}

// tokenPtr returns a pointer to a copy of v.
func tokenPtr[T any](v T) *T { return &v }

func TestCellSerial(t *testing.T) {
	t.Parallel()

	// Expected values come from xlsxwriter's _datetime_to_excel_datetime (python/.venv, xlsxwriter 3.3.4).
	tests := []struct {
		name string
		in   time.Time
		want float64
	}{
		{"with microseconds", time.Date(2024, 3, 9, 7, 5, 4, 123456000, time.UTC), 45360.29518661407},
		{"1900-01-01 is zero", time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC), 0},
		{"before the phantom leap day", time.Date(1900, 2, 28, 12, 0, 0, 0, time.UTC), 59.5},
		{"after the phantom leap day", time.Date(1900, 3, 1, 0, 0, 0, 0, time.UTC), 61},
		{"epoch plus half a day", time.Date(1899, 12, 31, 12, 0, 0, 0, time.UTC), 0.5},
		{"before the epoch", time.Date(1850, 6, 15, 6, 0, 0, 0, time.UTC), -18095.75},
		{"2000-01-01", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), 36526},
		{"sub-microsecond precision is truncated", time.Date(2000, 1, 1, 0, 0, 0, 999, time.UTC), 36526},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := cellSerial(tc.in); math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("cellSerial(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestConvertRawTokenTimeZeroOffsetFixedZone(t *testing.T) {
	t.Parallel()

	// A zero offset is treated as a naive datetime, whatever the zone is called.
	got, err := convertRawToken(time.Date(2000, 1, 1, 0, 0, 0, 0, time.FixedZone("UTC+0", 0)))
	if err != nil || got.kind != valueNumber || got.number != 36526 {
		t.Errorf("got %+v, %v; want the serial 36526", got, err)
	}
}
