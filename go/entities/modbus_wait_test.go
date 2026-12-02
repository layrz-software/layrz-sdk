package entities

import (
	"encoding/json"
	"testing"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

func TestModbusWaitCoercions(t *testing.T) {
	t.Log("Running tests for ModbusWait coercions")
	base := func(overrides string) string {
		return `{"status":"SENT","structure":"MULTIPLE","port_id":1,"split_each":2,"data_length":4,` +
			`"data_address":16,"function_code":3,"controller_address":1` + overrides + `}`
	}
	var w ModbusWait
	raw := `{"status":"ACK_RECEIVED","structure":"SINGLE","port_id":"7","split_each":"abc",` +
		`"data_length":"1A","data_address":"0x10","function_code":"03","controller_address":"FF"}`
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		t.Fatal(err)
	}
	want := ModbusWait{
		Status: enums.ModbusStatusAckReceived, Structure: enums.ModbusSchemaSingle, PortId: 7, SplitEach: 0,
		DataLength: 26, DataAddress: 16, FunctionCode: 3, ControllerAddress: 255,
	}
	if w != want {
		t.Errorf("got %+v, want %+v", w, want)
	}

	splitCases := map[string]int{`"split_each":true`: 1, `"split_each":2.5`: 0, `"split_each":null`: 0, `"split_each":"4"`: 4}
	for field, wantSplit := range splitCases {
		var got ModbusWait
		if err := json.Unmarshal([]byte(base(`,`+field)), &got); err != nil {
			t.Errorf("%s: %v", field, err)
			continue
		}
		if got.SplitEach != wantSplit {
			t.Errorf("%s: SplitEach = %d, want %d", field, got.SplitEach, wantSplit)
		}
	}

	for _, bad := range []string{`,"port_id":3.0`, `,"port_id":null`, `,"port_id":"x"`, `,"data_length":"xyz"`,
		`,"data_address":null`, `,"status":"NOPE"`, `,"structure":"NOPE"`, `,"function_code":2.5`} {
		if err := json.Unmarshal([]byte(base(bad)), &ModbusWait{}); err == nil {
			t.Errorf("%s: expected an error", bad)
		}
	}
	if err := json.Unmarshal([]byte(`{"status":"SENT","structure":"SINGLE"}`), &ModbusWait{}); err == nil {
		t.Error("missing numeric fields must be an error")
	}
}

func TestModbusStatusIsValid(t *testing.T) {
	t.Log("Running tests for ModbusStatus.IsValid")
	for _, s := range []enums.ModbusStatus{
		enums.ModbusStatusPending, enums.ModbusStatusWaitingForSend, enums.ModbusStatusSent,
		enums.ModbusStatusAckReceived, enums.ModbusStatusCancelled,
	} {
		if !s.IsValid() {
			t.Errorf("%s must be valid", s)
		}
	}
	if enums.ModbusStatus("pending").IsValid() || enums.ModbusStatus("").IsValid() {
		t.Error("unknown statuses must be invalid")
	}
}

func TestModbusConfigStrictness(t *testing.T) {
	t.Log("Running tests for ModbusConfig and ModbusParameter strictness")
	param := func(overrides string) string {
		return `{"schema":"MULTIPLE","split_each":"2","data_length":"1A","data_address":"0x10",` +
			`"function_code":"03","controller_address":"0X0a"` + overrides + `}`
	}
	var cfg ModbusConfig
	if err := json.Unmarshal([]byte(`{"port_id":"COM1","parameters":[`+param("")+`]}`), &cfg); err != nil {
		t.Fatal(err)
	}
	p := cfg.Parameters[0]
	if p.SplitEach != 2 || p.Length != 26 || p.Address != 16 || p.FunctionCode != 3 || p.ControllerAddress != 10 {
		t.Errorf("unexpected parameter %+v", p)
	}
	if cfg.IsEnabled {
		t.Error("is_enabled must default to false")
	}

	empty, _ := json.Marshal(ModbusConfig{PortId: "p"})
	if string(empty) != `{"port_id":"p","is_enabled":false,"parameters":[]}` {
		t.Errorf("nil parameters must marshal as [], got %s", empty)
	}

	for _, bad := range []string{
		`{"is_enabled":true}`, `{"port_id":3}`, `{"port_id":null}`,
		`{"port_id":"p","parameters":[` + param(`,"split_each":2.5`) + `]}`,
		`{"port_id":"p","parameters":[` + param(`,"data_length":"zz"`) + `]}`,
		`{"port_id":"p","parameters":[` + param(`,"schema":"OTHER"`) + `]}`,
	} {
		if err := json.Unmarshal([]byte(bad), &ModbusConfig{}); err == nil {
			t.Errorf("%s: expected an error", bad)
		}
	}

	// The deprecated alias keeps compiling for existing consumers.
	legacy := func(v ModubsParameter) ModubsParameter { return v }(p)
	if legacy != p {
		t.Error("ModubsParameter must alias ModbusParameter")
	}
}
