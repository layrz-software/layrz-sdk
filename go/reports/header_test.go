package reports

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

func TestFlatHeaderDefaultsToUnitSpans(t *testing.T) {
	h := NewReportHeader("A")

	if h.Colspan != 1 || h.Rowspan != 1 {
		t.Fatalf("spans = (%d, %d), want (1, 1)", h.Colspan, h.Rowspan)
	}

	var zero ReportHeader
	if zero.EffectiveColspan() != 1 || zero.EffectiveRowspan() != 1 {
		t.Fatalf("zero value effective spans = (%d, %d), want (1, 1)", zero.EffectiveColspan(), zero.EffectiveRowspan())
	}
}

func TestNegativeSpanRejected(t *testing.T) {
	for _, doc := range []string{
		`{"content":"A","colspan":0}`,
		`{"content":"A","rowspan":0}`,
		`{"content":"A","colspan":-2}`,
	} {
		var h ReportHeader
		if err := json.Unmarshal([]byte(doc), &h); !errors.Is(err, ErrInvalidSpan) {
			t.Errorf("Unmarshal(%s) error = %v, want ErrInvalidSpan", doc, err)
		}
	}

	p := ReportPage{Name: "P", Headers: []ReportHeader{{Content: "A", Colspan: -1}}}
	if err := p.Validate(); !errors.Is(err, ErrInvalidSpan) {
		t.Errorf("Validate() error = %v, want ErrInvalidSpan", err)
	}
}

func TestHeaderEffectiveValues(t *testing.T) {
	var h ReportHeader

	if h.EffectiveColor() != DefaultColor {
		t.Errorf("EffectiveColor() = %q, want %q", h.EffectiveColor(), DefaultColor)
	}

	if h.EffectiveAlign() != enums.TextAlignmentCenter {
		t.Errorf("EffectiveAlign() = %q, want center", h.EffectiveAlign())
	}

	set := ReportHeader{Color: "#000000", Align: enums.TextAlignmentRight, Colspan: 3, Rowspan: 2}
	if set.EffectiveColor() != "#000000" || set.EffectiveAlign() != enums.TextAlignmentRight ||
		set.EffectiveColspan() != 3 || set.EffectiveRowspan() != 2 {
		t.Errorf("explicit values were not preserved: %+v", set)
	}
}

func TestHeaderJSONRoundTrip(t *testing.T) {
	var zero ReportHeader
	got, err := json.Marshal(zero)
	if err != nil {
		t.Fatal(err)
	}

	const want = `{"content":null,"color":"#ffffff","align":"center","bold":false,"colspan":1,"rowspan":1}`
	if string(got) != want {
		t.Errorf("Marshal(zero) = %s, want %s", got, want)
	}

	in := ReportHeader{Content: "A", Color: "#ff0000", Align: enums.TextAlignmentLeft, Bold: true, Colspan: 2, Rowspan: 3}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}

	var out ReportHeader
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(in, out) {
		t.Errorf("round trip = %+v, want %+v", out, in)
	}
}

func TestHeaderUnmarshalDefaults(t *testing.T) {
	var h ReportHeader
	if err := json.Unmarshal([]byte(`{"content":12345678901234567890,"align":"RIGHT"}`), &h); err != nil {
		t.Fatal(err)
	}

	if n, ok := h.Content.(json.Number); !ok || n.String() != "12345678901234567890" {
		t.Errorf("Content = %#v, want json.Number 12345678901234567890", h.Content)
	}

	if h.Color != DefaultColor || h.Align != enums.TextAlignmentRight || h.Colspan != 1 || h.Rowspan != 1 {
		t.Errorf("defaults not applied: %+v", h)
	}

	if err := json.Unmarshal([]byte(`{"content":null}`), &h); err != nil || h.Content != nil {
		t.Errorf("null content = (%v, %v), want accepted nil", h.Content, err)
	}
}

func TestHeaderUnmarshalErrors(t *testing.T) {
	tests := map[string]string{
		"missing content": `{"color":"#fff"}`,
		"null color":      `{"content":"A","color":null}`,
		"bad align":       `{"content":"A","align":"top"}`,
		"bad bold":        `{"content":"A","bold":"yes"}`,
		"not an object":   `[1]`,
		"null document":   `null`,
	}

	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			var h ReportHeader
			err := json.Unmarshal([]byte(doc), &h)
			if err == nil {
				t.Fatalf("Unmarshal(%s) succeeded, want an error", doc)
			}

			if !strings.Contains(err.Error(), "report header") && !errors.Is(err, ErrInvalidJSON) {
				t.Errorf("error %q does not identify the header", err)
			}
		})
	}
}
