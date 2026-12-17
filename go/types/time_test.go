package types

import (
	"encoding/json"
	"testing"
)

func TestTime(t *testing.T) {
	t.Log("Running tests for Time marshal/unmarshal")

	jsonData := `"14:30:45"`

	var tm Time
	err := json.Unmarshal([]byte(jsonData), &tm)
	if err != nil {
		t.Fatalf("Failed to unmarshal Time: %v", err)
	}

	marshaled, err := json.Marshal(tm)
	if err != nil {
		t.Fatalf("Failed to marshal Time: %v", err)
	}

	if string(marshaled) != `"14:30:45"` {
		t.Errorf("Expected \"14:30:45\", got %s", string(marshaled))
	}
}

func TestTimeNull(t *testing.T) {
	t.Log("Running tests for Time with null value")

	jsonData := `"null"`

	var tm Time
	err := json.Unmarshal([]byte(jsonData), &tm)
	if err != nil {
		t.Fatalf("Failed to unmarshal null Time: %v", err)
	}
}

func TestTimeMicroseconds(t *testing.T) {
	t.Log("Running tests for Time with fractional seconds (Python time.isoformat)")
	for input, want := range map[string]string{
		`"08:30"`:           `"08:30:00"`,
		`"08:30:00.250000"`: `"08:30:00.250000"`,
		`"08:30:00.5"`:      `"08:30:00.500000"`,
	} {
		var tm Time
		if err := json.Unmarshal([]byte(input), &tm); err != nil {
			t.Fatalf("%s: %v", input, err)
		}
		out, _ := json.Marshal(tm)
		if string(out) != want {
			t.Errorf("%s -> %s, want %s", input, out, want)
		}
	}
}
