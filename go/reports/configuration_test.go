package reports

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestReportConfigurationDecodesValid(t *testing.T) {
	var c ReportConfiguration
	if err := json.Unmarshal([]byte(`{"title":"Monthly","pages_count":3,"extra":true}`), &c); err != nil {
		t.Fatal(err)
	}

	if c != (ReportConfiguration{Title: "Monthly", PagesCount: 3}) {
		t.Errorf("decoded = %+v", c)
	}
}

func TestReportConfigurationRejectsInvalid(t *testing.T) {
	cases := map[string]string{
		"empty object":      `{}`,
		"missing title":     `{"pages_count":1}`,
		"missing count":     `{"title":"a"}`,
		"null title":        `{"title":null,"pages_count":1}`,
		"null count":        `{"title":"a","pages_count":null}`,
		"title is number":   `{"title":1,"pages_count":1}`,
		"title is bool":     `{"title":true,"pages_count":1}`,
		"count is string":   `{"title":"a","pages_count":"1"}`,
		"count is fraction": `{"title":"a","pages_count":2.5}`,
		"count is float":    `{"title":"a","pages_count":2.0}`,
		"count is bool":     `{"title":"a","pages_count":true}`,
		"not an object":     `[]`,
		"null document":     `null`,
	}

	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			c := ReportConfiguration{Title: "keep", PagesCount: 9}
			err := json.Unmarshal([]byte(doc), &c)

			if !errors.Is(err, ErrInvalidJSON) {
				t.Fatalf("error = %v, want ErrInvalidJSON", err)
			}

			if c != (ReportConfiguration{Title: "keep", PagesCount: 9}) {
				t.Errorf("value changed on error: %+v", c)
			}
		})
	}
}

func TestReportConfigurationRoundTrip(t *testing.T) {
	in := ReportConfiguration{Title: "Ünïcode", PagesCount: 0}

	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != `{"title":"Ünïcode","pages_count":0}` {
		t.Errorf("encoded = %s", data)
	}

	var out ReportConfiguration
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}

	if out != in {
		t.Errorf("round trip = %+v, want %+v", out, in)
	}
}
