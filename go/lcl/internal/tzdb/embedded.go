package tzdb

import (
	"archive/zip"
	"bytes"
	_ "embed" // go:embed of the generated database
	"fmt"
	"io"
	"strings"
	"sync"
)

//go:embed zoneinfo.zip
var zoneinfoZip []byte

//go:embed VERSION
var version string

var (
	archiveOnce sync.Once
	archive     *zip.Reader
	archiveErr  error
)

// Version describes the tzdata release the embedded database was generated from, e.g. "2026.6 (IANA 2026f)".
func Version() string {
	return strings.TrimSpace(version)
}

// openArchive parses the embedded zip once.
func openArchive() (*zip.Reader, error) {
	archiveOnce.Do(func() {
		archive, archiveErr = zip.NewReader(bytes.NewReader(zoneinfoZip), int64(len(zoneinfoZip)))
	})
	return archive, archiveErr
}

// readEmbedded returns the TZif bytes of a zone from the embedded database.
func readEmbedded(name string) ([]byte, error) {
	zr, err := openArchive()
	if err != nil {
		return nil, fmt.Errorf("open embedded zoneinfo: %w", err)
	}
	f, err := zr.Open(name)
	if err != nil {
		return nil, fmt.Errorf("embedded zone %s: %w", name, err)
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(f)
}
