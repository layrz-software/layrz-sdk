package entities

import (
	"testing"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

func TestAssetPrimary(t *testing.T) {
	t.Log("Running tests for Asset.Primary")

	devices := func(primary ...bool) []Device {
		out := make([]Device, len(primary))
		for i, p := range primary {
			out[i] = Device{Id: int64(i + 1), IsPrimary: p}
		}
		return out
	}

	tests := []struct {
		name   string
		asset  *Asset
		wantID int64 // 0 means nil expected
	}{
		{"nil receiver", nil, 0},
		{"single with primary", &Asset{OperationMode: enums.AssetOperationModeSingle, Devices: devices(false, true)}, 2},
		{"multiple with primary", &Asset{OperationMode: enums.AssetOperationModeMultiple, Devices: devices(true)}, 1},
		{"several primaries first wins", &Asset{OperationMode: enums.AssetOperationModeMultiple, Devices: devices(false, true, true)}, 2},
		{"no devices", &Asset{OperationMode: enums.AssetOperationModeSingle}, 0},
		{"no primary device", &Asset{OperationMode: enums.AssetOperationModeSingle, Devices: devices(false, false)}, 0},
		{"assetmultiple", &Asset{OperationMode: enums.AssetOperationModeAssetMultiple, Devices: devices(true)}, 0},
		{"disconnected", &Asset{OperationMode: enums.AssetOperationModeDisconnected, Devices: devices(true)}, 0},
		{"static", &Asset{OperationMode: enums.AssetOperationModeStatic, Devices: devices(true)}, 0},
		{"zone", &Asset{OperationMode: enums.AssetOperationModeZone, Devices: devices(true)}, 0},
		{"empty mode", &Asset{Devices: devices(true)}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.asset.Primary()
			if tt.wantID == 0 {
				if got != nil {
					t.Fatalf("expected nil, got device %d", got.Id)
				}
				return
			}
			if got == nil || got.Id != tt.wantID {
				t.Fatalf("expected device %d, got %+v", tt.wantID, got)
			}
		})
	}
}
