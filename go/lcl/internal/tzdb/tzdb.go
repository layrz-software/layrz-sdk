// Package tzdb resolves IANA time zone names for the LCL engine.
//
// Lookups try an embedded copy of the database generated from the Python tzdata package first (see README.md) and
// consult the host zoneinfo directories only for zones the embedded data does not contain, so results never depend
// on the host. Go's own embedded database (time/tzdata) and the zoneinfo.zip that ships with the Go toolchain are
// deliberately never used, and the host copy must not win over the embedded one: they are built with backzone data
// (as are Debian and Ubuntu's tzdata packages), so zones such as Europe/Amsterdam carry pre-1970 history that
// Python's tzdata does not have.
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
	cache        sync.Map // zone name -> *time.Location
	systemMu     sync.RWMutex
	systemReader = readSystem // host zoneinfo lookup; replaceable by tests
)

// Load returns the location for an IANA zone name.
//
// "" and "UTC" yield time.UTC and "Local" yields time.Local, like time.LoadLocation. Any other name is read from the
// embedded database and, only when the embedded data does not contain it, from the host zoneinfo database. Results are cached. When the zone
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
	systemMu.RLock()
	system := systemReader
	systemMu.RUnlock()
	loc, err := loadWith(name, system)
	if err != nil {
		return nil, err
	}
	actual, _ := cache.LoadOrStore(name, loc)
	return actual.(*time.Location), nil //nolint:forcetypeassert // only *time.Location is stored
}

// loadWith resolves a zone from the embedded database first and, only when the embedded data does not contain the
// name, with the given system reader (nil data means "not available").
func loadWith(name string, system func(string) []byte) (*time.Location, error) {
	if !validName(name) {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	data, err := readEmbedded(name)
	if err == nil {
		loc, lerr := time.LoadLocationFromTZData(name, data)
		if lerr != nil {
			return nil, fmt.Errorf("embedded zone %s: %w", name, lerr)
		}
		return loc, nil
	}
	if system != nil {
		if data := system(name); data != nil {
			if loc, lerr := time.LoadLocationFromTZData(name, data); lerr == nil {
				return loc, nil
			}
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrNotFound, name)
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

// SetSystemReader replaces the host zoneinfo lookup (nil restores the default) and clears the cache. It exists so
// tests can inject host data; production code never calls it.
func SetSystemReader(read func(string) []byte) {
	if read == nil {
		read = readSystem
	}
	systemMu.Lock()
	systemReader = read
	systemMu.Unlock()
	cache.Clear()
}
