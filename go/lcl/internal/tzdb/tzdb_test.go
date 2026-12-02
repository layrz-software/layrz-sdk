package tzdb

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// amsterdamEpoch is -2000000000: Go's backzone data says AMT (+0:19:32), Python's tzdata says WET.
const amsterdamEpoch = -2000000000

func TestEmbeddedMatchesPythonTzdata(t *testing.T) {
	loc, err := loadWith("Europe/Amsterdam", nil)
	if err != nil {
		t.Fatal(err)
	}
	got := time.Unix(amsterdamEpoch, 0).In(loc).Format("2006-01-02 15:04:05 MST")
	if want := "1906-08-16 20:26:40 WET"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// fixedOffsetReader returns a system reader that serves a fixed-offset zone for every name, to prove who wins.
func fixedOffsetReader(t *testing.T) func(string) []byte {
	t.Helper()
	data, err := readEmbedded("Etc/GMT-5")
	if err != nil {
		t.Fatal(err)
	}
	return func(string) []byte { return data }
}

func TestLoadPrefersEmbeddedOverSystem(t *testing.T) {
	called := false
	data := fixedOffsetReader(t)
	loc, err := loadWith("Europe/Amsterdam", func(n string) []byte { called = true; return data(n) })
	if err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("system reader consulted although the zone is embedded")
	}
	if got := time.Unix(amsterdamEpoch, 0).In(loc).Format("2006-01-02 15:04:05 MST"); got != "1906-08-16 20:26:40 WET" {
		t.Fatalf("got %q, want embedded data", got)
	}
}

func TestLoadFallsBackToSystem(t *testing.T) {
	data, err := readEmbedded("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	loc, err := loadWith("Host/Only", func(string) []byte { return data })
	if err != nil || loc == nil || loc.String() != "Host/Only" {
		t.Fatalf("host-only zone not resolved: %v, %v", loc, err)
	}
}

func TestLoadIgnoresCorruptSystemData(t *testing.T) {
	if _, err := loadWith("Host/Only", func(string) []byte { return []byte("garbage") }); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestLoadUnknownEverywhere(t *testing.T) {
	if _, err := loadWith("Not/AZone", func(string) []byte { return nil }); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if _, err := loadWith("Not/AZone", nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("nil system: err = %v, want ErrNotFound", err)
	}
}

func TestLoadUnknownZone(t *testing.T) {
	for _, name := range []string{"Not/AZone", "../etc/passwd", "/abs", "a//b", "a/./b", "bad\\name", "Europe/"} {
		if _, err := Load(name); !errors.Is(err, ErrNotFound) {
			t.Errorf("Load(%q) err = %v, want ErrNotFound", name, err)
		}
	}
}

func TestLoadSpecialNames(t *testing.T) {
	for name, want := range map[string]*time.Location{"": time.UTC, "UTC": time.UTC, "Local": time.Local} {
		got, err := Load(name)
		if err != nil || got != want {
			t.Errorf("Load(%q) = %v, %v", name, got, err)
		}
	}
}

func TestLoadCaches(t *testing.T) {
	a, err := Load("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Load("Europe/Madrid")
	if a != b {
		t.Fatal("second Load returned a different *time.Location")
	}
}

func TestLoadIgnoresConflictingSystemReader(t *testing.T) {
	SetSystemReader(fixedOffsetReader(t))
	t.Cleanup(func() { SetSystemReader(nil) })
	loc, err := Load("Europe/Amsterdam")
	if err != nil {
		t.Fatal(err)
	}
	if got := time.Unix(amsterdamEpoch, 0).In(loc).Format("MST"); got != "WET" {
		t.Fatalf("abbreviation = %q, want WET", got)
	}
}

func TestZoneinfoEnvDirectory(t *testing.T) {
	dir := t.TempDir()
	data, err := readEmbedded("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "Custom"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Custom", "Zone"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ZONEINFO", dir)
	SetSystemReader(nil) // reset the cache
	if _, err := Load("Custom/Zone"); err != nil {
		t.Fatalf("zone from ZONEINFO dir: %v", err)
	}
	SetSystemReader(nil)
}

func TestVersion(t *testing.T) {
	if Version() == "" {
		t.Fatal("empty embedded version")
	}
}
