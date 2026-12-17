package entities

import (
	"encoding/json"
	"testing"
)

// These parity tests compare the Go entities with the Python layrz_sdk of this repository (the
// current data contract), against the golden fixtures trigger, locator and asset_current generated
// by interop/parity/generate_current.py. Each case decodes the Python input into the Go entity,
// marshals it back and requires the same keys, null-vs-present behaviour, value types and number
// text as Python's model_dump(mode="json", by_alias=True).

// currentDivergences lists the deliberate differences with the current Python SDK. Each one is
// asserted, so it cannot rot.
var currentDivergences = map[string]divergence{}

// stripOmittedDefaults removes the keys Go leaves out when they carry only the Python default:
// the devices-service contract is Python 4.2.11 where they do not exist: Device.model (null) and
// Asset.authenticated_users / authenticated_assets (empty list). A Python consumer fills them
// with the very same defaults, so the decoded model is identical.
func stripOmittedDefaults(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, e := range t {
			if k == "model" && e == nil {
				continue
			}
			if arr, ok := e.([]any); ok && len(arr) == 0 && (k == "authenticated_users" || k == "authenticated_assets") {
				continue
			}
			out[k] = stripOmittedDefaults(e)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = stripOmittedDefaults(e)
		}
		return out
	}
	return v
}

// runCurrentGroup runs a golden group of the current Python SDK. The only normalization on top of
// exact equality is dropping the omitted defaults from the Python expectation.
func runCurrentGroup(t *testing.T, group string, run parityRunner) {
	t.Helper()
	opts := parityOpts()
	opts.normalizeWant = stripOmittedDefaults
	runParityGroup(t, group, run, opts, currentDivergences)
}

func TestParityTrigger(t *testing.T) {
	runCurrentGroup(t, "trigger", func(_ *testing.T, input json.RawMessage) (any, error) {
		var trigger Trigger
		if err := json.Unmarshal(input, &trigger); err != nil {
			return nil, err
		}
		return toGeneric(trigger)
	})
}

func TestParityLocator(t *testing.T) {
	runCurrentGroup(t, "locator", func(_ *testing.T, input json.RawMessage) (any, error) {
		var locator Locator
		if err := json.Unmarshal(input, &locator); err != nil {
			return nil, err
		}
		return toGeneric(locator)
	})
}

func TestParityAssetCurrent(t *testing.T) {
	runCurrentGroup(t, "asset_current", func(_ *testing.T, input json.RawMessage) (any, error) {
		var asset Asset
		if err := json.Unmarshal(input, &asset); err != nil {
			return nil, err
		}
		return toGeneric(asset)
	})
}

func TestParityAssetConstants(t *testing.T) {
	runCurrentGroup(t, "asset_constants", func(_ *testing.T, input json.RawMessage) (any, error) {
		var constants AssetConstants
		if err := json.Unmarshal(input, &constants); err != nil {
			return nil, err
		}
		return toGeneric(constants)
	})
}
