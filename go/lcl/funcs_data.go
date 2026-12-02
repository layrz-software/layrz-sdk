package lcl

import (
	crand "crypto/rand"
	"fmt"
	"math/big"
	"math/rand/v2"
	"time"
)

// lookupWithDefault implements dict.get(key, default) for the optional second argument.
func lookupWithDefault(d *Dict, args []Value, def Value) (Value, error) {
	if len(args) > 1 {
		def = args[1]
	}
	v, found, err := dictLookup(d, args[0])
	if err != nil {
		return nil, err
	}
	if !found {
		return def, nil
	}
	return v, nil
}

func fnGetParam(e *engine, args []Value) (Value, error) {
	if len(args) > 2 {
		return arity(2, len(args)), nil
	}
	a0, err := first(args)
	if err != nil {
		return nil, err
	}
	if a0 == nil {
		return nil, nil
	}
	if _, ok := a0.(string); !ok {
		return fmt.Sprintf("Argument 0 should be a string, got %s", typeName(a0)), nil
	}
	return lookupWithDefault(e.payload, args, nil)
}

// sensorLookup is shared by GET_SENSOR and GET_PREVIOUS_SENSOR.
func sensorLookup(d *Dict, args []Value) (Value, error) {
	if len(args) < 1 {
		return arity(1, len(args)), nil
	}
	if len(args) > 2 {
		return arity(2, len(args)), nil
	}
	if args[0] == nil {
		return nil, nil
	}
	return lookupWithDefault(d, args, nil)
}

func fnGetSensor(e *engine, args []Value) (Value, error) {
	return sensorLookup(e.sensors, args)
}

func fnGetPreviousSensor(e *engine, args []Value) (Value, error) {
	return sensorLookup(e.previousSensors, args)
}

func fnConstant(_ *engine, args []Value) (Value, error) {
	if len(args) > 1 {
		return arity(1, len(args)), nil
	}
	return first(args)
}

func fnGetCustomField(e *engine, args []Value) (Value, error) {
	if len(args) > 2 {
		return arity(2, len(args)), nil
	}
	a0, err := first(args)
	if err != nil {
		return nil, err
	}
	if a0 == nil {
		return nil, nil
	}
	return lookupWithDefault(e.customFields, args, "")
}

// constantLookup implements the zero-argument functions that read asset_constants.
func constantLookup(e *engine, args []Value, key string, def Value) (Value, error) {
	if len(args) > 0 {
		return arity(0, len(args)), nil
	}
	if v, ok := e.assetConstants.Get(key); ok {
		return v, nil
	}
	return def, nil
}

func fnGetDistanceTraveled(e *engine, args []Value) (Value, error) {
	return constantLookup(e, args, "distanceTraveled", newInt(0))
}

func fnGetTimeDifference(e *engine, args []Value) (Value, error) {
	return constantLookup(e, args, "timeElapsed", newInt(0))
}

func fnPrimaryDevice(e *engine, args []Value) (Value, error) {
	return constantLookup(e, args, "primaryDevice", nil)
}

// presence implements IS_PARAMETER_PRESENT and IS_SENSOR_PRESENT.
func presence(d *Dict, args []Value) (Value, error) {
	if len(args) > 1 {
		return arity(1, len(args)), nil
	}
	a0, err := first(args)
	if err != nil {
		return nil, err
	}
	if a0 == nil {
		return nil, nil
	}
	_, found, err := dictLookup(d, a0)
	return found, err
}

func fnIsParameterPresent(e *engine, args []Value) (Value, error) {
	return presence(e.payload, args)
}

func fnIsSensorPresent(e *engine, args []Value) (Value, error) {
	return presence(e.sensors, args)
}

func fnIf(_ *engine, args []Value) (Value, error) {
	if len(args) != 3 {
		return arity(3, len(args)), nil
	}
	if args[0] == nil {
		return nil, nil
	}
	if truthy(args[0]) {
		return args[1], nil
	}
	return args[2], nil
}

func fnIsNone(_ *engine, args []Value) (Value, error) {
	if len(args) != 1 {
		return arity(1, len(args)), nil
	}
	return args[0] == nil, nil
}

func fnVersion(e *engine, args []Value) (Value, error) {
	if len(args) > 0 {
		return arity(0, len(args)), nil
	}
	return fmt.Sprintf("LCL %s - Layrz SDK Runtime", e.sdkVersion), nil
}

func fnNow(_ *engine, _ []Value) (Value, error) {
	return float64(time.Now().UnixMicro()) / 1e6, nil
}

func fnRandom(_ *engine, args []Value) (Value, error) {
	if len(args) != 2 {
		return arity(2, len(args)), nil
	}
	if anyNil(args[0], args[1]) {
		return nil, nil
	}
	r := rand.Float64()
	hi, err := pyFloat(args[1])
	if err != nil {
		return nil, err
	}
	lo, err := pyFloat(args[0])
	if err != nil {
		return nil, err
	}
	return r*(hi-lo) + lo, nil
}

func fnRandomInt(_ *engine, args []Value) (Value, error) {
	if len(args) != 2 {
		return arity(2, len(args)), nil
	}
	if anyNil(args[0], args[1]) {
		return nil, nil
	}
	lo, err := pyInt(args[0])
	if err != nil {
		return nil, err
	}
	hi, err := pyInt(args[1])
	if err != nil {
		return nil, err
	}
	if hi.Cmp(lo) < 0 {
		return nil, fmt.Errorf("empty range in randint(%s, %s)", lo, hi)
	}
	span := new(big.Int).Sub(hi, lo)
	span.Add(span, big.NewInt(1))
	if span.IsInt64() {
		return new(big.Int).Add(lo, big.NewInt(rand.Int64N(span.Int64()))), nil
	}
	return new(big.Int).Add(lo, randBelow(span)), nil
}

// randBelow returns a uniform value in [0, n) for an n that does not fit in int64.
func randBelow(n *big.Int) *big.Int {
	r, err := crand.Int(crand.Reader, n)
	if err != nil {
		return new(big.Int)
	}
	return r
}
