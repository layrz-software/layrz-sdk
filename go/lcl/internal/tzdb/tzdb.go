// Package tzdb resolves IANA time zone names for the LCL engine.
//
// Lookups try the host zoneinfo directories first and fall back to an embedded copy of the database generated from
// the Python tzdata package (see README.md). Go's own embedded database (time/tzdata) and the zoneinfo.zip that
// ships with the Go toolchain are deliberately never used: they are built with backzone data, so zones such as
// Europe/Amsterdam carry pre-1970 history that Python's tzdata does not have.
package tzdb

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// ErrNotFound is wrapped by the errors Load returns for a zone name that exists nowhere.
var ErrNotFound = errors.New("unknown time zone")

var (
	cache         sync.Map // zone name -> *time.Location
	systemEnabled = true   // false forces the embedded database (tests)
	systemMu      sync.RWMutex
)

// Load returns the location for an IANA zone name.
//
// "" and "UTC" yield time.UTC and "Local" yields time.Local, like time.LoadLocation. Any other name is read from the
// host zoneinfo database when available and from the embedded database otherwise. Results are cached. When the zone
// cannot be found the returned error wraps ErrNotFound.
func Load(name string) (*time.Location, error) {
	switch name {
	case "", "UTC":
		return time.UTC, nil
	case "Local":
		return time.Local, nil
	}
	if cached, ok := cache.Load(name); ok {
		return cached.(*time.Location), nil //nolint:forcetypeassert // only *time.Location is stored
	}
	loc, err := loadWith(name, readSystem)
	if err != nil {
		return nil, err
	}
	actual, _ := cache.LoadOrStore(name, loc)
	return actual.(*time.Location), nil //nolint:forcetypeassert // only *time.Location is stored
}

// loadWith resolves a zone with the given system reader (nil data means "not available") and the embedded database.
func loadWith(name string, system func(string) []byte) (*time.Location, error) {
	if !validName(name) {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	if system != nil {
		if data := system(name); data != nil {
			if loc, err := time.LoadLocationFromTZData(name, data); err == nil {
				return loc, nil
			}
		}
	}
	data, err := readEmbedded(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	loc, err := time.LoadLocationFromTZData(name, data)
	if err != nil {
		return nil, fmt.Errorf("embedded zone %s: %w", name, err)
	}
	return loc, nil
}

// validName rejects names that could escape the zoneinfo directory.
func validName(name string) bool {
	if name == "" || name[0] == '/' || strings.ContainsAny(name, "\\\x00") {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// SetSystemLookup enables or disables the host zoneinfo lookup and clears the cache. It exists so tests can force
// the embedded database; production code never calls it.
func SetSystemLookup(enabled bool) {
	systemMu.Lock()
	systemEnabled = enabled
	systemMu.Unlock()
	cache.Clear()
}
