package lcl

import (
	"errors"
	"fmt"
	"math/big"
	"path"
	"strings"
	"time"
	_ "time/tzdata" // embed the IANA database so zone names resolve without system tzdata
)

// Limits that mirror CPython's datetime.fromtimestamp behavior.
const (
	maxCYear   = 2147483647 + 1900
	minCYear   = -2147483648 + 1900
	secsPerDay = 86400
)

func fnUnixToStr(_ *engine, args []Value) (Value, error) {
	if len(args) < 2 {
		return arity(2, len(args)), nil
	}
	if anyNil(args[0], args[1]) {
		return nil, nil
	}
	loc := time.UTC
	if len(args) > 2 {
		if args[2] == nil {
			return nil, nil
		}
		var err error
		if loc, err = resolveZone(args[2]); err != nil {
			return nil, err
		}
	}
	ts, err := pyInt(args[0])
	if err != nil {
		return nil, err
	}
	local, err := fromTimestamp(ts, loc)
	if err != nil {
		return nil, err
	}
	format, ok := args[1].(string)
	if !ok {
		return nil, fmt.Errorf("strftime() argument 1 must be str, not %s", typeName(args[1]))
	}
	return strftime(format, local), nil
}

// resolveZone mirrors zoneinfo.ZoneInfo(key) with the script's "unknown zone falls back to UTC" handling.
func resolveZone(key Value) (*time.Location, error) {
	name, ok := key.(string)
	if !ok {
		if isUnhashable(key) {
			return nil, unhashableError(key)
		}
		return nil, fmt.Errorf("expected str, bytes or os.PathLike object, not %s", typeName(key))
	}
	if len(name) > 0 && name[0] == '/' {
		return nil, fmt.Errorf("ZoneInfo keys may not be absolute paths, got: %s", name)
	}
	clean := path.Clean(name)
	if len(clean) != len(name) {
		return nil, fmt.Errorf("ZoneInfo keys must be normalized relative paths, got: %s", name)
	}
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return nil, fmt.Errorf("ZoneInfo keys must refer to subdirectories of TZPATH, got: %s", name)
	}
	if name == "Local" {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC, nil //nolint:nilerr // ZoneInfoNotFoundError falls back to UTC
	}
	return loc, nil
}

// fromTimestamp mirrors datetime.fromtimestamp(ts, UTC).astimezone(loc), including its range errors.
func fromTimestamp(ts *big.Int, loc *time.Location) (time.Time, error) {
	if !ts.IsInt64() {
		return time.Time{}, errors.New("timestamp out of range for platform time_t")
	}
	secs := ts.Int64()
	year := civilYear(floorDiv(secs, secsPerDay))
	if year > maxCYear || year < minCYear {
		return time.Time{}, errors.New("[Errno 75] Value too large for defined data type")
	}
	if year < 1 || year > 9999 {
		return time.Time{}, fmt.Errorf("year must be in 1..9999, not %d", year)
	}
	local := time.Unix(secs, 0).In(loc)
	if y := local.Year(); y < 1 || y > 9999 {
		return time.Time{}, errors.New("date value out of range")
	}
	return local, nil
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// civilYear returns the proleptic Gregorian year of a day count since 1970-01-01.
func civilYear(days int64) int64 {
	z := days + 719468
	era := floorDiv(z, 146097)
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	if mp >= 10 {
		y++
	}
	return y
}
