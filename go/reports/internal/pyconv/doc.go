// Package pyconv emulates the CPython value semantics that the Python report
// exporter applies to cell content: str(), truthiness, int(), float() and the
// repr of floats.
//
// Supported input types are nil, bool, every int and uint width,
// float32/float64, string, json.Number (integer semantics when the literal has
// no '.', 'e' or 'E') and time.Time/*time.Time. Pointers to these types are
// dereferenced; a nil pointer behaves like nil (Python None).
//
// Errors map to Python exceptions: [ErrValue] is a ValueError (the caller
// falls back to the raw content) and [ErrType] is a TypeError/AttributeError
// (the caller fails).
//
// Documented deviations from CPython:
//
//   - Int and Float accept ASCII digits only. Python also accepts other
//     Unicode decimal digits (int("٣") == 3); here they give ErrValue.
//   - Int returns int64. Python integers are unbounded, so any finite value
//     that does not fit in int64 (for example int(1e30), which Python
//     converts fine) gives ErrValue. Infinities are different: Python raises
//     OverflowError, which the exporter does not catch, so Int returns
//     ErrType (the caller fails). NaN gives ErrValue, as ValueError does.
//   - Str of slices, arrays, maps, structs and other composite values uses
//     Go's "%v" formatting, not the Python repr of the equivalent container.
//   - Str of a time.Time always renders a UTC offset, because a Go time always
//     carries a location. Python omits the offset for naive datetimes.
//   - float32 values are widened to float64 before conversion, so
//     Str(float32(0.1)) is "0.10000000149011612", as Python would print the
//     same widened double.
package pyconv
