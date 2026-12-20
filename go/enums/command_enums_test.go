package enums

import (
	"encoding/json"
	"testing"
)

func TestCommandDefinitionSourceJSON(t *testing.T) {
	wire := []string{"FLESPI", "CUSTOM", "LAYRZ_LINK", "BLE", "SERIAL", "PSG", "NATIVE"}
	for _, w := range wire {
		var got CommandDefinitionSource
		if err := json.Unmarshal([]byte(`"`+w+`"`), &got); err != nil {
			t.Fatalf("%s: %v", w, err)
		}
		if got.String() != w {
			t.Errorf("%s: got %q", w, got)
		}
		out, err := json.Marshal(got)
		if err != nil || string(out) != `"`+w+`"` {
			t.Errorf("%s: marshal got %s, %v", w, out, err)
		}
	}
	if CommandDefinitionSourceNative != "NATIVE" {
		t.Errorf("NATIVE constant is %q", CommandDefinitionSourceNative)
	}

	var fb CommandDefinitionSource
	if err := json.Unmarshal([]byte(`"SOMETHING_NEW"`), &fb); err != nil || fb != CommandDefinitionSourceCustom {
		t.Errorf("fallback got %q, %v", fb, err)
	}
	if out, _ := json.Marshal(CommandDefinitionSource("")); string(out) != `"CUSTOM"` {
		t.Errorf("zero value marshals as %s", out)
	}
	if err := json.Unmarshal([]byte(`5`), &fb); err == nil {
		t.Error("expected an error for a non-string value")
	}
}

func TestCommandPayloadDataTypeJSON(t *testing.T) {
	wire := []string{
		"STRING", "INTEGER", "FLOAT", "BOOLEAN", "CHOICE", "CHOICE_INDEX", "NESTED", "LIST", "BLUETOOTH_PAIR",
	}
	for _, w := range wire {
		var got CommandPayloadDataType
		if err := json.Unmarshal([]byte(`"`+w+`"`), &got); err != nil || got.String() != w {
			t.Errorf("%s: got %q, %v", w, got, err)
		}
		if out, _ := json.Marshal(got); string(out) != `"`+w+`"` {
			t.Errorf("%s: marshal got %s", w, out)
		}
	}

	var fb CommandPayloadDataType
	if err := json.Unmarshal([]byte(`"nope"`), &fb); err != nil || fb != CommandPayloadDataTypeString {
		t.Errorf("fallback got %q, %v", fb, err)
	}
	if out, _ := json.Marshal(CommandPayloadDataType("")); string(out) != `"STRING"` {
		t.Errorf("zero value marshals as %s", out)
	}
}

func TestConfIoTNamespaceJSON(t *testing.T) {
	for _, w := range []string{"COMMANDS", "CONFIG", "DEVICE_CONFIG", "UNKNOWN"} {
		var got ConfIoTNamespace
		if err := json.Unmarshal([]byte(`"`+w+`"`), &got); err != nil || got.String() != w {
			t.Errorf("%s: got %q, %v", w, got, err)
		}
	}

	var fb ConfIoTNamespace
	if err := json.Unmarshal([]byte(`"nope"`), &fb); err != nil || fb != ConfIoTNamespaceUnknown {
		t.Errorf("fallback got %q, %v", fb, err)
	}
}
