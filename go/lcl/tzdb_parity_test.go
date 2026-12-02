package lcl

import (
	"encoding/binary"
	"strings"
	"testing"

	"github.com/layrz-software/layrz-sdk/go/v4/lcl/internal/tzdb"
)

// fixedOffsetTZif builds a minimal TZif v1 file with a single local time type: a fixed offset named "BAD".
func fixedOffsetTZif(offsetSeconds int32) []byte {
	buf := make([]byte, 0, 64)
	buf = append(buf, "TZif"...)
	buf = append(buf, 0)                   // version 1
	buf = append(buf, make([]byte, 15)...) // reserved
	// isutcnt, isstdcnt, leapcnt, timecnt, typecnt, charcnt
	for _, n := range []uint32{0, 0, 0, 0, 1, 4} {
		buf = binary.BigEndian.AppendUint32(buf, n)
	}
	buf = binary.BigEndian.AppendUint32(buf, uint32(offsetSeconds)) //nolint:gosec // test data
	buf = append(buf, 0, 0)                                         // isdst, abbreviation index
	buf = append(buf, "BAD\x00"...)
	return buf
}

// TestParityFixturesConflictingHostZoneinfo reruns the whole parity corpus while the host zoneinfo lookup returns a
// conflicting fixed-offset zone for real zone names (as a backzone-built Debian/Ubuntu tzdata would): results must
// still come from the embedded database. Names that exist nowhere (case 1130 and friends) stay unknown, so the fake
// host only answers for zones that the embedded database also contains.
func TestParityFixturesConflictingHostZoneinfo(t *testing.T) {
	conflicting := fixedOffsetTZif(5 * 3600)
	tzdb.SetSystemReader(func(name string) []byte {
		if strings.Contains(name, "/") && !strings.HasPrefix(name, "Nowhere") {
			return conflicting
		}
		return nil
	})
	t.Cleanup(func() { tzdb.SetSystemReader(nil) })
	TestParityFixtures(t)
}
