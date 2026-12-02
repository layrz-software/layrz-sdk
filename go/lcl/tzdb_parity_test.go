package lcl

import (
	"testing"

	"github.com/layrz-software/layrz-sdk/go/v4/lcl/internal/tzdb"
)

// TestParityFixturesEmbeddedZoneinfo reruns the whole parity corpus with the host zoneinfo disabled, which is the
// situation of a bare container: every zone must then resolve through the embedded database.
func TestParityFixturesEmbeddedZoneinfo(t *testing.T) {
	tzdb.SetSystemLookup(false)
	t.Cleanup(func() { tzdb.SetSystemLookup(true) })
	TestParityFixtures(t)
}
