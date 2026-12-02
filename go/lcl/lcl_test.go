package lcl

import (
	"math/big"
	"testing"
)

// run performs a script with the given context dictionaries (JSON objects, "" for empty) and decodes the result.
func run(t *testing.T, script string, ctx map[string]string) Value {
	t.Helper()
	in := Input{Script: script, SDKVersion: "4.34.0"}
	dict := func(name string) *Dict {
		src, ok := ctx[name]
		if !ok {
			return nil
		}
		v, err := DecodeJSON([]byte(src))
		if err != nil {
			t.Fatalf("bad test context %s: %v", name, err)
		}
		return v.(*Dict)
	}
	in.Payload, in.Sensors, in.PreviousSensors = dict("payload"), dict("sensors"), dict("previous_sensors")
	in.AssetConstants, in.CustomFields = dict("asset_constants"), dict("custom_fields")
	out := New(in).Perform()
	v, err := DecodeJSON([]byte(out))
	if err != nil {
		t.Fatalf("%s: result %q is not JSON: %v", script, out, err)
	}
	return v
}

// want compares a decoded result with an expectation: nil, bool, string, int (any Python int), float64.
func want(t *testing.T, script string, got Value, expected any) {
	t.Helper()
	switch e := expected.(type) {
	case nil:
		if got != nil {
			t.Errorf("%s = %v, want None", script, got)
		}
	case bool:
		if g, ok := got.(bool); !ok || g != e {
			t.Errorf("%s = %v, want %v", script, got, e)
		}
	case string:
		if g, ok := got.(string); !ok || g != e {
			t.Errorf("%s = %v, want %q", script, got, e)
		}
	case int:
		if c, un := cmpNumbers(got, big.NewInt(int64(e))); !isNumber(got) || un || c != 0 {
			t.Errorf("%s = %v, want %d", script, got, e)
		}
	case float64:
		if c, un := cmpNumbers(got, e); !isNumber(got) || un || c != 0 {
			t.Errorf("%s = %v, want %v", script, got, e)
		}
	}
}

type scenario struct {
	script string
	ctx    map[string]string
	want   any
}

func runScenarios(t *testing.T, name string, list []scenario) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		for _, s := range list {
			want(t, s.script, run(t, s.script, s.ctx), s.want)
		}
	})
}

var (
	none      map[string]string
	noneVal   any
	notReal   = "Invalid arguments - must be real number, not str"
	mismatch  = "Invalid data types - arg1: str - arg2: float"
	invalHex  = "Invalid hex string"
	invalInt  = "Invalid int value"
	pyTestCfg = map[string]map[string]string{}
)

func TestLCLScenarios(t *testing.T) {
	_ = pyTestCfg
	runScenarios(t, "get_param", []scenario{
		{`GET_PARAM("test.param", None)`, map[string]string{"payload": `{"test.param": 10}`}, 10.0},
		{`GET_PARAM("test.param", None)`, map[string]string{"payload": `{}`}, noneVal},
	})
	runScenarios(t, "get_sensor", []scenario{
		{`GET_SENSOR("test.sensor", None)`, map[string]string{"sensors": `{"test.sensor": 10}`}, 10.0},
		{`GET_SENSOR("test.sensor", None)`, map[string]string{"sensors": `{}`}, noneVal},
	})
	runScenarios(t, "constant", []scenario{
		{`CONSTANT(True)`, none, true}, {`CONSTANT(False)`, none, false}, {`CONSTANT(None)`, none, noneVal},
		{`CONSTANT(10)`, none, 10.0},
	})
	runScenarios(t, "get_custom_field", []scenario{
		{`GET_CUSTOM_FIELD("test.custom_field")`, map[string]string{"custom_fields": `{"test.custom_field": 10}`}, 10.0},
		{`GET_CUSTOM_FIELD("test.custom_field")`, map[string]string{"custom_fields": `{}`}, ""},
	})
	runScenarios(t, "compare", []scenario{
		{`COMPARE(CONSTANT(10), CONSTANT(10))`, none, true}, {`COMPARE(CONSTANT(10), None)`, none, noneVal},
		{`COMPARE(CONSTANT(10), CONSTANT(20))`, none, false},
	})
	runScenarios(t, "or_operator", []scenario{
		{`OR_OPERATOR(CONSTANT(True), CONSTANT(False))`, none, true},
		{`OR_OPERATOR(CONSTANT(False), CONSTANT(False))`, none, false},
		{`OR_OPERATOR(CONSTANT(True), CONSTANT(True))`, none, true},
		{`OR_OPERATOR(CONSTANT(False), CONSTANT(None))`, none, noneVal},
	})
	runScenarios(t, "and_operator", []scenario{
		{`AND_OPERATOR(CONSTANT(True), CONSTANT(False))`, none, false},
		{`AND_OPERATOR(CONSTANT(False), CONSTANT(False))`, none, false},
		{`AND_OPERATOR(CONSTANT(True), CONSTANT(True))`, none, true},
		{`AND_OPERATOR(CONSTANT(False), CONSTANT(None))`, none, noneVal},
	})
	runScenarios(t, "arithmetic", []scenario{
		{`SUM(CONSTANT(10), CONSTANT(20))`, none, 30.0}, {`SUM(CONSTANT(10), None)`, none, noneVal},
		{`SUBSTRACT(CONSTANT(10), CONSTANT(20))`, none, -10.0}, {`SUBSTRACT(CONSTANT(20), CONSTANT(10))`, none, 10.0},
		{`SUBSTRACT(CONSTANT(10), None)`, none, noneVal},
		{`MULTIPLY(CONSTANT(10), CONSTANT(20))`, none, 200.0}, {`MULTIPLY(CONSTANT(10), None)`, none, noneVal},
		{`DIVIDE(CONSTANT(10), CONSTANT(20))`, none, 0.5}, {`DIVIDE(CONSTANT(20), CONSTANT(10))`, none, 2.0},
		{`DIVIDE(CONSTANT(10), None)`, none, noneVal},
	})
	runScenarios(t, "conversions", []scenario{
		{`TO_BOOL(1)`, none, true}, {`TO_BOOL(0)`, none, false}, {`TO_BOOL(None)`, none, noneVal},
		{`TO_BOOL("True")`, none, true}, {`TO_BOOL("False")`, none, true},
		{`TO_STR(1)`, none, "1"}, {`TO_STR(1.1)`, none, "1.1"}, {`TO_STR(True)`, none, "True"},
		{`TO_STR(None)`, none, noneVal},
		{`TO_INT(1.5)`, none, 1}, {`TO_INT("1")`, none, 1}, {`TO_INT(True)`, none, 1}, {`TO_INT(None)`, none, noneVal},
		{`TO_FLOAT(0)`, none, 0.0}, {`TO_FLOAT(1)`, none, 1.0}, {`TO_FLOAT(1.1)`, none, 1.1},
		{`TO_FLOAT("Hello")`, none, notReal},
	})
	runScenarios(t, "ceil_floor_round_sqrt", []scenario{
		{`CEIL(1.2)`, none, 2}, {`CEIL(1.5)`, none, 2}, {`CEIL("hola")`, none, notReal}, {`CEIL(True)`, none, 1},
		{`CEIL(None)`, none, noneVal},
		{`FLOOR(1.2)`, none, 1}, {`FLOOR(1.5)`, none, 1}, {`FLOOR("hola")`, none, notReal}, {`FLOOR(True)`, none, 1},
		{`FLOOR(None)`, none, noneVal},
		{`ROUND(1.2)`, none, 1}, {`ROUND(1.5)`, none, 2}, {`ROUND("hola")`, none, notReal}, {`ROUND(True)`, none, 1},
		{`ROUND(None)`, none, noneVal},
		{`SQRT(4)`, none, 2}, {`SQRT(9)`, none, 3}, {`SQRT("hola")`, none, notReal}, {`SQRT(True)`, none, 1},
		{`SQRT(None)`, none, noneVal},
	})
	runScenarios(t, "concat", []scenario{
		{`CONCAT("Hello", " ", "World")`, none, "Hello World"}, {`CONCAT("Hello", None, "World")`, none, noneVal},
		{`CONCAT("Hello", 10, "World")`, none, "Hello10World"}, {`CONCAT("Hello", True, "World")`, none, "HelloTrueWorld"},
	})
	runScenarios(t, "comparisons", []scenario{
		{`GREATER_THAN_OR_EQUALS_TO(10, 10)`, none, true}, {`GREATER_THAN_OR_EQUALS_TO(10, 20)`, none, false},
		{`GREATER_THAN_OR_EQUALS_TO(20, 10)`, none, true}, {`GREATER_THAN_OR_EQUALS_TO(10, None)`, none, noneVal},
		{`GREATER_THAN(10, 10)`, none, false}, {`GREATER_THAN(20, 10)`, none, true}, {`GREATER_THAN(None, 10)`, none, noneVal},
		{`LESS_THAN_OR_EQUALS_TO(10, 10)`, none, true}, {`LESS_THAN_OR_EQUALS_TO(20, 10)`, none, false},
		{`LESS_THAN(10, 10)`, none, false}, {`LESS_THAN(10, 20)`, none, true}, {`LESS_THAN(10, None)`, none, noneVal},
		{`DIFFERENT(10, 10)`, none, false}, {`DIFFERENT(10, 20)`, none, true}, {`DIFFERENT(None, 10)`, none, noneVal},
		{`DIFFERENT("Hola", 10)`, none, mismatch},
	})
	runScenarios(t, "hex", []scenario{
		{`HEX_TO_STR("48656c6c6f")`, none, "Hello"}, {`HEX_TO_STR("0x48656c6c6f")`, none, "Hello"},
		{`HEX_TO_STR("1")`, none, invalHex}, {`STR_TO_HEX("Hello")`, none, "48656c6c6f"},
		{`HEX_TO_INT("0xff")`, none, 255}, {`HEX_TO_INT("0x1")`, none, 1}, {`HEX_TO_INT("Helo")`, none, invalHex},
		{`INT_TO_HEX(15)`, none, "f"}, {`INT_TO_HEX(1)`, none, "1"}, {`INT_TO_HEX("Hello")`, none, invalInt},
	})
	runScenarios(t, "context_readers", []scenario{
		{`GET_DISTANCE_TRAVELED()`, map[string]string{"asset_constants": `{"distanceTraveled": 10}`}, 10.0},
		{`GET_DISTANCE_TRAVELED()`, map[string]string{"asset_constants": `{}`}, 0.0},
		{`GET_PREVIOUS_SENSOR("test.sensor")`, map[string]string{"previous_sensors": `{"test.sensor": 10}`}, 10.0},
		{`GET_PREVIOUS_SENSOR("test.sensor")`, map[string]string{"previous_sensors": `{}`}, noneVal},
		{`IS_PARAMETER_PRESENT("test.param")`, map[string]string{"payload": `{"test.param": 10}`}, true},
		{`IS_PARAMETER_PRESENT("test.param")`, map[string]string{"payload": `{}`}, false},
		{`IS_SENSOR_PRESENT("test.sensor")`, map[string]string{"sensors": `{"test.sensor": 10}`}, true},
		{`IS_SENSOR_PRESENT("test.sensor")`, map[string]string{"sensors": `{}`}, false},
		{`GET_TIME_DIFFERENCE()`, map[string]string{"asset_constants": `{"timeElapsed": 10}`}, 10},
		{`GET_TIME_DIFFERENCE()`, map[string]string{"asset_constants": `{}`}, 0},
		{`PRIMARY_DEVICE()`, map[string]string{"asset_constants": `{"primaryDevice": "test"}`}, "test"},
		{`PRIMARY_DEVICE()`, map[string]string{"asset_constants": `{}`}, noneVal},
	})
	runScenarios(t, "ranges", []scenario{
		{`INSIDE_RANGE(10, 20, 30)`, none, false}, {`INSIDE_RANGE(10, 5, 30)`, none, true},
		{`INSIDE_RANGE(10, 5, 15)`, none, true}, {`INSIDE_RANGE(None, 15, 30)`, none, noneVal},
		{`OUTSIDE_RANGE(10, 20, 30)`, none, true}, {`OUTSIDE_RANGE(10, 5, 30)`, none, false},
		{`OUTSIDE_RANGE(10, 5, 15)`, none, false}, {`OUTSIDE_RANGE(10, 15, None)`, none, noneVal},
	})
	runScenarios(t, "if_regex_logic", []scenario{
		{`IF(True, 10, 20)`, none, 10.0}, {`IF(False, 10, 20)`, none, 20.0}, {`IF(None, 10, 20)`, none, noneVal},
		{`IF(True, None, 20)`, none, noneVal},
		{`REGEX("1. Hello world", "^[0-9]+\.\ \w+")`, none, true},
		{`REGEX("1. Hello world", "^[0-9]+\.\w+")`, none, false},
		{`REGEX("Hello world", None)`, none, noneVal},
		{`IS_NONE(None)`, none, true}, {`IS_NONE(10)`, none, false},
		{`NOT(True)`, none, false}, {`NOT(None)`, none, noneVal}, {`NOT(10)`, none, false},
	})
	runScenarios(t, "strings", []scenario{
		{`CONTAINS("Hello", "Hello World")`, none, true}, {`CONTAINS("Hello World", 15)`, none, false},
		{`STARTS_WITH("Hello", "Hello World")`, none, true}, {`STARTS_WITH("World", "Hello World")`, none, false},
		{`ENDS_WITH("World", "Hello World")`, none, true}, {`ENDS_WITH("Hello World", None)`, none, noneVal},
		{`SUBSTRING("Hello World", 0, 5)`, none, "Hello"}, {`SUBSTRING("Hello World", 6)`, none, "World"},
		{`VERSION()`, none, "LCL 4.34.0 - Layrz SDK Runtime"},
	})
}

func TestNondeterministic(t *testing.T) {
	if f, ok := run(t, `NOW()`, nil).(float64); !ok || f < 1.7e9 {
		t.Errorf("NOW() = %v", f)
	}
	if f, ok := run(t, `RANDOM(0, 1)`, nil).(float64); !ok || f < 0 || f > 1 {
		t.Errorf("RANDOM(0, 1) = %v", f)
	}
	i, ok := run(t, `RANDOM_INT(1, 3)`, nil).(*big.Int)
	if !ok || i.Int64() < 1 || i.Int64() > 3 {
		t.Errorf("RANDOM_INT(1, 3) = %v", i)
	}
}

func TestPerformJSON(t *testing.T) {
	cases := map[string]string{
		`{"script": "GET_PARAM('temp') * 0.1", "payload": {"temp": 215}}`:             `21.5`,
		`{"script": "GET_PARAM('t')", "payload": {"t": 1.0, "u": 1}}`:                 `1.0`,
		`{"script": "payload", "payload": {"b": NaN, "a": [Infinity, -Infinity, 1]}}`: `{"b": NaN, "a": [Infinity, -Infinity, 1]}`,
		`{"script": "'\u00e9\ud83d\ude00'"}`:                                          `"\u00e9\ud83d\ude00"`,
		`{"script": 5}`:                                                               `"Invalid arguments - eval() arg 1 must be a string, bytes or code object"`,
		`{"script": "1", "payload": []}`:                                              `"Invalid arguments - payload must be a JSON object"`,
		`{"script": "1", "payload": null}`:                                            `1`,
	}
	for in, out := range cases {
		if got := PerformJSON([]byte(in)); got != out {
			t.Errorf("PerformJSON(%s) = %s, want %s", in, got, out)
		}
	}
}

func TestFloatRepr(t *testing.T) {
	cases := map[float64]string{
		1: "1.0", 0.1: "0.1", 1e16: "1e+16", 1e15: "1000000000000000.0", 1e-5: "1e-05", 0.0001: "0.0001",
		123456789.123456789: "123456789.12345679", 5e-324: "5e-324", -2.5e-7: "-2.5e-07", 1.5e300: "1.5e+300",
	}
	for f, want := range cases {
		if got := floatRepr(f); got != want {
			t.Errorf("floatRepr(%v) = %s, want %s", f, got, want)
		}
	}
}
