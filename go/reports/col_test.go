package reports

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

func TestNewReportColDefaults(t *testing.T) {
	c := NewReportCol(1)

	want := ReportCol{
		Content: 1, Color: "#ffffff", Align: enums.TextAlignmentLeft, DataType: DataTypeStr,
		DatetimeFormat: "%Y-%m-%d %H:%M:%S",
	}
	if !reflect.DeepEqual(c, want) {
		t.Errorf("NewReportCol(1) = %+v, want %+v", c, want)
	}
}

func TestColEffectiveValues(t *testing.T) {
	var c ReportCol

	if c.EffectiveColor() != DefaultColor || c.EffectiveAlign() != enums.TextAlignmentLeft ||
		c.EffectiveDataType() != DataTypeStr || c.EffectiveDatetimeFormat() != DefaultDatetimeFormat {
		t.Errorf("zero value does not resolve to the defaults: %+v", c)
	}

	set := ReportCol{Color: "#000", Align: enums.TextAlignmentJustify, DataType: DataTypeBool, DatetimeFormat: "%Y"}
	if set.EffectiveColor() != "#000" || set.EffectiveAlign() != enums.TextAlignmentJustify ||
		set.EffectiveDataType() != DataTypeBool || set.EffectiveDatetimeFormat() != "%Y" {
		t.Errorf("explicit values were not preserved: %+v", set)
	}
}

func TestColMarshalJSONMatchesPythonDump(t *testing.T) {
	got, err := json.Marshal(NewReportCol(1))
	if err != nil {
		t.Fatal(err)
	}

	const want = `{"content":1,"color":"#ffffff","text_color":null,"align":"left","data_type":"str",` +
		`"datetime_format":"%Y-%m-%d %H:%M:%S","currency_symbol":"","bold":false,"lock":false}`
	if string(got) != want {
		t.Errorf("Marshal = %s\nwant      %s", got, want)
	}

	// The zero value serialises with the effective values too.
	var zero ReportCol
	zeroGot, err := json.Marshal(zero)
	if err != nil {
		t.Fatal(err)
	}

	if string(zeroGot) != `{"content":null,`+want[len(`{"content":1,`):] {
		t.Errorf("Marshal(zero) = %s", zeroGot)
	}
}

func TestColJSONRoundTrip(t *testing.T) {
	text := "#123456"
	in := ReportCol{
		Content: "x", Color: "#ff0000", TextColor: &text, Align: enums.TextAlignmentRight, DataType: DataTypeCurrency,
		DatetimeFormat: "%d/%m/%Y", CurrencySymbol: "$", Bold: true, Lock: true,
	}

	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}

	var out ReportCol
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(in, out) {
		t.Errorf("round trip = %+v, want %+v", out, in)
	}
}

func TestColUnmarshalDefaultsAndNumbers(t *testing.T) {
	var c ReportCol
	if err := json.Unmarshal([]byte(`{"content":1.50,"text_color":null}`), &c); err != nil {
		t.Fatal(err)
	}

	if n, ok := c.Content.(json.Number); !ok || n.String() != "1.50" {
		t.Errorf("Content = %#v, want json.Number 1.50", c.Content)
	}

	want := NewReportCol(c.Content)
	if !reflect.DeepEqual(c, want) {
		t.Errorf("defaults = %+v, want %+v", c, want)
	}
}

func TestColUnmarshalErrors(t *testing.T) {
	tests := map[string]string{
		"missing content":  `{"color":"#fff"}`,
		"unknown datatype": `{"content":1,"data_type":"decimal"}`,
		"uppercase type":   `{"content":1,"data_type":"STR"}`,
		"null datatype":    `{"content":1,"data_type":null}`,
		"null format":      `{"content":1,"datetime_format":null}`,
		"bad align":        `{"content":1,"align":"top"}`,
		"bad lock":         `{"content":1,"lock":1}`,
		"null element":     `null`,
	}

	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			var c ReportCol
			if err := json.Unmarshal([]byte(doc), &c); err == nil {
				t.Fatalf("Unmarshal(%s) succeeded, want an error", doc)
			}
		})
	}

	var c ReportCol
	if err := json.Unmarshal([]byte(`{"content":1,"data_type":"decimal"}`), &c); !errors.Is(err, ErrInvalidJSON) {
		t.Errorf("error = %v, want ErrInvalidJSON", err)
	}
}

func TestRowJSON(t *testing.T) {
	got, err := json.Marshal(ReportRow{})
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != `{"content":[],"compact":false}` {
		t.Errorf("Marshal(empty row) = %s", got)
	}

	var row ReportRow
	if err := json.Unmarshal([]byte(`{}`), &row); err != nil {
		t.Fatal(err)
	}

	if row.Content == nil || len(row.Content) != 0 || row.Compact {
		t.Errorf("empty object decoded to %#v", row)
	}

	if err := json.Unmarshal([]byte(`{"content":[{"content":2}],"compact":true}`), &row); err != nil {
		t.Fatal(err)
	}

	if len(row.Content) != 1 || !row.Compact || row.Content[0].Color != DefaultColor {
		t.Errorf("row decoded to %#v", row)
	}

	for _, doc := range []string{`{"content":null}`, `{"content":[null]}`, `{"content":[{}]}`, `{"compact":null}`, `7`} {
		if err := json.Unmarshal([]byte(doc), &row); err == nil {
			t.Errorf("Unmarshal(%s) succeeded, want an error", doc)
		}
	}
}
