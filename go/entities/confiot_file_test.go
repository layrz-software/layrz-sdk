package entities

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

func TestConfIoTFileRoundTrip(t *testing.T) {
	raw, err := os.ReadFile("../../interop/commands/confiot_commands.json")
	if err != nil {
		t.Fatal(err)
	}

	var file ConfIoTFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if file.Namespace != enums.ConfIoTNamespaceCommands || file.Rev != 1 || len(file.Configuration) != 2 {
		t.Fatalf("unexpected file: %+v", file)
	}

	commands := file.CommandsConfiguration()
	if len(commands) != 2 {
		t.Fatalf("expected 2 commands, got %d", len(commands))
	}
	first := commands[0]
	if first.Name != "message_text" || first.Sources[0] != enums.CommandDefinitionSourceLayrzLink {
		t.Errorf("unexpected first command: %+v", first)
	}
	if got := first.Payload[0]; got.DataType != enums.CommandPayloadDataTypeInteger || got.MinValue == nil ||
		got.MinValue.Float64() != 5 || got.MaxValue.Float64() != 140 {
		t.Errorf("unexpected first payload: %+v", got)
	}
	if commands[1].Sources[0] != enums.CommandDefinitionSourceNative {
		t.Errorf("unexpected second command: %+v", commands[1])
	}

	// Each command must survive a decode/encode cycle with every key present.
	for i, entry := range file.Configuration {
		want, _ := json.Marshal(entry)
		got, err := json.Marshal(commands[i])
		if err != nil {
			t.Fatal(err)
		}
		var gotAny, wantAny any
		_ = json.Unmarshal(got, &gotAny)
		_ = json.Unmarshal(want, &wantAny)
		if !reflect.DeepEqual(gotAny, wantAny) {
			t.Errorf("command %d round trip mismatch\n got: %s\nwant: %s", i, got, want)
		}
	}

	// 5.0 keeps its float formatting, and null keys are written.
	out, _ := json.Marshal(first)
	want := `{"name":"message_text","description":"","sources":["LAYRZ_LINK"],"payload":[{"parameter":"fuel_load_10",` +
		`"description":"manual fuel load","dataType":"INTEGER","isRequired":null,"minValue":5.0,"maxValue":140.0,` +
		`"minLength":null,"maxLength":null,"choices":null,"regexPattern":null,"nested":null,"maxQuantity":null}]}`
	if string(out) != want {
		t.Errorf("unexpected encoding\n got: %s\nwant: %s", out, want)
	}
}

func TestConfIoTFileDefaultsAndNamespace(t *testing.T) {
	var file ConfIoTFile
	if err := json.Unmarshal([]byte(`{}`), &file); err != nil {
		t.Fatal(err)
	}
	if file.Namespace != enums.ConfIoTNamespaceUnknown || file.Rev != 1 || file.Configuration != nil {
		t.Errorf("unexpected defaults: %+v", file)
	}
	out, _ := json.Marshal(file)
	if string(out) != `{"namespace":"UNKNOWN","rev":1,"configuration":null}` {
		t.Errorf("unexpected encoding %s", out)
	}

	// Not a COMMANDS file: nothing is parsed.
	cfg := ConfIoTFile{
		Namespace:     enums.ConfIoTNamespaceConfig,
		Rev:           1,
		Configuration: []map[string]any{{"name": "x", "sources": []any{}, "payload": []any{}}},
	}
	if got := cfg.CommandsConfiguration(); got != nil {
		t.Errorf("expected nil for a CONFIG file, got %v", got)
	}
}

func TestConfIoTFileDropsInvalidEntries(t *testing.T) {
	raw := `{"namespace":"COMMANDS","rev":2,"configuration":[
		{"name":"ok","sources":["BLE","FUTURE"],"payload":[]},
		{"sources":[],"payload":[]},
		{"name":"no_payload","sources":[]},
		{"name":"bad_param","sources":[],"payload":[{"description":"no parameter"}]},
		{"name":"bad_type","sources":[],"payload":[{"parameter":"p","dataType":null}]}
	]}`

	var file ConfIoTFile
	if err := json.Unmarshal([]byte(raw), &file); err != nil {
		t.Fatal(err)
	}
	commands := file.CommandsConfiguration()
	if len(commands) != 1 || commands[0].Name != "ok" {
		t.Fatalf("expected only the valid entry, got %+v", commands)
	}
	if commands[0].Sources[1] != enums.CommandDefinitionSourceCustom {
		t.Errorf("unknown source should fall back to CUSTOM, got %q", commands[0].Sources[1])
	}
}

func TestCommandPayloadDefinitionUnknownDataType(t *testing.T) {
	var def CommandPayloadDefinition
	if err := json.Unmarshal([]byte(`{"parameter":"p","dataType":"WHATEVER"}`), &def); err != nil {
		t.Fatal(err)
	}
	if def.DataType != enums.CommandPayloadDataTypeString {
		t.Errorf("got %q", def.DataType)
	}
}

func TestConfIoTFileModifiedConfiguration(t *testing.T) {
	var file ConfIoTFile
	raw := `{"namespace":"COMMANDS","configuration":[{"name":"a","sources":[],"payload":[]}]}`
	if err := json.Unmarshal([]byte(raw), &file); err != nil {
		t.Fatal(err)
	}

	file.Configuration[0]["name"] = "changed"
	commands := file.CommandsConfiguration()
	if len(commands) != 1 || commands[0].Name != "changed" {
		t.Errorf("expected the modified entry, got %+v", commands)
	}
}

func TestCommandDefinitionIgnoresLegacyTranslationKey(t *testing.T) {
	var def CommandDefinition
	raw := `{"name":"n","description":null,"sources":["NATIVE"],"payload":[],"translationKey":null}`
	if err := json.Unmarshal([]byte(raw), &def); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(def)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"name":"n","description":null,"sources":["NATIVE"],"payload":[]}`; string(out) != want {
		t.Errorf("unexpected encoding\n got: %s\nwant: %s", out, want)
	}
}
