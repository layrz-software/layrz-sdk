package entities

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"
)

func TestValidatePayloadSharedCases(t *testing.T) {
	raw, err := os.ReadFile("../../interop/commands/validation_cases.json")
	if err != nil {
		t.Fatal(err)
	}

	var cases struct {
		Definition CommandDefinition `json:"definition"`
		Cases      []struct {
			Name       string         `json:"name"`
			Payload    map[string]any `json:"payload"`
			Violations []struct {
				Path    string `json:"path"`
				Message string `json:"message"`
			} `json:"violations"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.Cases) < 40 {
		t.Fatalf("expected the shared table, got %d cases", len(cases.Cases))
	}

	for _, tc := range cases.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			err := ValidatePayload(cases.Definition, tc.Payload)
			if len(tc.Violations) == 0 {
				if err != nil {
					t.Fatalf("expected a valid payload, got %v", err)
				}
				return
			}

			var verr *CommandValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("expected *CommandValidationError, got %v", err)
			}
			want := make([]CommandViolation, len(tc.Violations))
			for i, v := range tc.Violations {
				want[i] = CommandViolation{Path: v.Path, Message: v.Message}
			}
			if !reflect.DeepEqual(verr.Violations, want) {
				t.Errorf("violations mismatch\n got: %v\nwant: %v", verr.Violations, want)
			}
		})
	}
}

func TestValidatePayloadNumericTypes(t *testing.T) {
	def := CommandDefinition{Payload: []CommandPayloadDefinition{{Parameter: "n", DataType: "INTEGER"}}}
	for _, v := range []any{int(1), int64(2), uint8(3), float32(4), json.Number("5"), json.Number("6.0")} {
		if err := ValidatePayload(def, map[string]any{"n": v}); err != nil {
			t.Errorf("%T(%v): %v", v, v, err)
		}
	}
	for _, v := range []any{json.Number("1.5"), json.Number("x"), "1", true} {
		if err := ValidatePayload(def, map[string]any{"n": v}); err == nil {
			t.Errorf("%T(%v): expected an error", v, v)
		}
	}
	if err := ValidatePayload(def, nil); err != nil {
		t.Errorf("nil payload: %v", err)
	}
}

func TestValidatePayloadInvalidRegex(t *testing.T) {
	pattern := `(?=a)a`
	def := CommandDefinition{Payload: []CommandPayloadDefinition{
		{Parameter: "s", DataType: "STRING", RegexPattern: &pattern},
	}}

	err := ValidatePayload(def, map[string]any{"s": "a"})
	var verr *CommandValidationError
	if !errors.As(err, &verr) || len(verr.Violations) != 1 || verr.Violations[0].Message != "has an invalid regex pattern" {
		t.Fatalf("got %v", err)
	}
	if verr.Error() != "invalid command payload: s: has an invalid regex pattern" {
		t.Errorf("Error() = %q", verr.Error())
	}
}
