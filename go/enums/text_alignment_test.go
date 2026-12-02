package enums

import (
	"encoding/json"
	"testing"
)

func TestTextAlignmentValues(t *testing.T) {
	t.Log("Running tests for TextAlignment values")
	cases := map[TextAlignment]string{
		TextAlignmentLeft:    "left",
		TextAlignmentCenter:  "center",
		TextAlignmentRight:   "right",
		TextAlignmentJustify: "justify",
	}

	for got, want := range cases {
		if string(got) != want {
			t.Errorf("Expected %q, got %q", want, got)
		}
	}
}

func TestTextAlignmentUnmarshalJSON(t *testing.T) {
	t.Log("Running tests for TextAlignment JSON decoding")
	cases := map[string]TextAlignment{
		`"left"`:    TextAlignmentLeft,
		`"LEFT"`:    TextAlignmentLeft,
		`"Center"`:  TextAlignmentCenter,
		`"right"`:   TextAlignmentRight,
		`"RIGHT"`:   TextAlignmentRight,
		`"justify"`: TextAlignmentJustify,
		`"JUSTIFY"`: TextAlignmentJustify,
	}

	for in, want := range cases {
		var got TextAlignment
		if err := json.Unmarshal([]byte(in), &got); err != nil {
			t.Errorf("Failed to unmarshal %s: %v", in, err)
			continue
		}

		if got != want {
			t.Errorf("Expected %q for %s, got %q", want, in, got)
		}
	}
}

func TestTextAlignmentUnmarshalJSONInvalid(t *testing.T) {
	t.Log("Running tests for TextAlignment invalid JSON input")
	for _, in := range []string{`"middle"`, `""`, `123`, `null1`, `{}`} {
		var got TextAlignment
		if err := json.Unmarshal([]byte(in), &got); err == nil {
			t.Errorf("Expected error for %s, got value %q", in, got)
		}
	}
}

func TestTextAlignmentUnmarshalText(t *testing.T) {
	t.Log("Running tests for TextAlignment text decoding")
	var got TextAlignment
	if err := got.UnmarshalText([]byte("CENTER")); err != nil {
		t.Fatalf("Failed to unmarshal text: %v", err)
	}

	if got != TextAlignmentCenter {
		t.Errorf("Expected %q, got %q", TextAlignmentCenter, got)
	}

	if err := got.UnmarshalText([]byte("nope")); err == nil {
		t.Error("Expected error for unknown value")
	}
}

func TestTextAlignmentRoundTrip(t *testing.T) {
	t.Log("Running tests for TextAlignment round trip")
	type wrapper struct {
		Align TextAlignment `json:"align"`
	}

	for _, v := range []TextAlignment{TextAlignmentLeft, TextAlignmentCenter, TextAlignmentRight, TextAlignmentJustify} {
		data, err := json.Marshal(wrapper{Align: v})
		if err != nil {
			t.Fatalf("Failed to marshal %q: %v", v, err)
		}

		want := `{"align":"` + string(v) + `"}`
		if string(data) != want {
			t.Errorf("Expected %s, got %s", want, data)
		}

		var back wrapper
		if err := json.Unmarshal(data, &back); err != nil {
			t.Fatalf("Failed to unmarshal %s: %v", data, err)
		}

		if back.Align != v {
			t.Errorf("Expected %q after round trip, got %q", v, back.Align)
		}
	}
}
