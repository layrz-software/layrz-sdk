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

func TestLoadFallsBackToEmbedded(t *testing.T) {
	missing := func(string) []byte { return nil }
	loc, err := loadWith("America/Mexico_City", missing)
	if err != nil {
		t.Fatal(err)
	}
	if loc.String() != "America/Mexico_City" {
		t.Fatalf("name = %q", loc.String())
	}
}

func TestLoadPrefersSystemData(t *testing.T) {
	embedded, err := readEmbedded("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	called := false
	loc, err := loadWith("Asia/Tokyo", func(string) []byte { called = true; return embedded })
	if err != nil || !called || loc == nil {
		t.Fatalf("system reader not used: called=%v err=%v", called, err)
	}
}

func TestLoadIgnoresCorruptSystemData(t *testing.T) {
	loc, err := loadWith("Asia/Tokyo", func(string) []byte { return []byte("garbage") })
	if err != nil || loc == nil {
		t.Fatalf("corrupt system data must fall back to embedded: %v", err)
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
	SetSystemLookup(false)
	t.Cleanup(func() { SetSystemLookup(true) })
	a, err := Load("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Load("Europe/Madrid")
	if a != b {
		t.Fatal("second Load returned a different *time.Location")
	}
}

func TestSystemLookupDisabledUsesEmbedded(t *testing.T) {
	SetSystemLookup(false)
	t.Cleanup(func() { SetSystemLookup(true) })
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
	if _, err := Load("Custom/Zone"); err != nil {
		t.Fatalf("zone from ZONEINFO dir: %v", err)
	}
	SetSystemLookup(true) // reset the cache
}

func TestVersion(t *testing.T) {
	if Version() == "" {
		t.Fatal("empty embedded version")
	}
}
