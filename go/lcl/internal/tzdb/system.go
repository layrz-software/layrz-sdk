package tzdb

import (
	"os"
	"path/filepath"
)

// systemDirs are the host zoneinfo directories Go's time package checks on Unix, in order.
var systemDirs = []string{
	"/usr/share/zoneinfo/",
	"/usr/share/lib/zoneinfo/",
	"/usr/lib/locale/TZ/",
	"/etc/zoneinfo/",
}

// readSystem returns the TZif bytes of a zone from the ZONEINFO directory or the standard host directories, or nil
// when the host has no such file (or system lookups are disabled).
func readSystem(name string) []byte {
	systemMu.RLock()
	enabled := systemEnabled
	systemMu.RUnlock()
	if !enabled {
		return nil
	}
	dirs := systemDirs
	if env := os.Getenv("ZONEINFO"); env != "" {
		dirs = append([]string{env}, dirs...)
	}
	for _, dir := range dirs {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err == nil {
			return data
		}
	}
	return nil
}
