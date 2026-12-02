package reports

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/pyconv"
)

var (
	// ErrHeaderLayout is wrapped by every error that reports a header grid that cannot be placed: an overlap, a hole or
	// a rowspan that overflows the header block.
	ErrHeaderLayout = errors.New("reports: invalid header layout")

	// ErrHeaderMismatch is wrapped by the error returned when a page declares both Headers and HeaderRows and the two
	// disagree on the number of columns.
	ErrHeaderMismatch = errors.New("reports: headers and header rows disagree")

	// ErrHeaderMatrix is wrapped by the errors returned for a malformed column-major header matrix.
	ErrHeaderMatrix = errors.New("reports: invalid header matrix")

	// ErrInvalidSpan is wrapped by the errors returned for a colspan or rowspan smaller than 1.
	ErrInvalidSpan = errors.New("reports: invalid span")

	// ErrInvalidJSON is wrapped by the errors returned when a JSON document does not describe a valid report model:
	// a missing required field, a null in a non-nullable field, an unknown enum value or a value of the wrong shape.
	ErrInvalidJSON = errors.New("reports: invalid JSON")
)

// reportError carries a message written with the same wording as the Python engine plus a sentinel that callers
// can test with errors.Is.
type reportError struct {
	kind error
	msg  string
}

// Error returns the Python-compatible message.
func (e *reportError) Error() string { return e.msg }

// Unwrap returns the sentinel the error belongs to.
func (e *reportError) Unwrap() error { return e.kind }

// newError builds a reportError whose message is fmt.Sprintf(format, args...) and whose sentinel is kind.
func newError(kind error, format string, args ...any) error {
	return &reportError{kind: kind, msg: fmt.Sprintf(format, args...)}
}

// quote renders a header content for an error message the way Python's repr does. Strings follow repr exactly, see
// quoteString; every other value takes the form Python's str() gives it (None, True, 1.0, ...) through pyconv.Str,
// which is what repr prints for those types. Times and composite values (slices, maps) are rendered like str() and
// %v respectively, which differs from Python's repr and is listed in the package documentation.
func quote(v any) string {
	if s, ok := v.(string); ok {
		return quoteString(s)
	}

	return pyconv.Str(v)
}

// quoteString returns the Python repr of s. It uses single quotes unless s contains a single quote and no double
// quote, in which case it uses double quotes. The chosen delimiter, the backslash, \t, \n and \r are escaped with a
// backslash, every other non-printable character as \xNN, \uNNNN or \UNNNNNNNN, and printable characters (letters,
// marks, numbers, punctuation, symbols and the ASCII space, whatever the script) are kept as they are.
func quoteString(s string) string {
	delim := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		delim = '"'
	}

	var b strings.Builder

	b.WriteRune(delim)

	for _, r := range s {
		switch {
		case r == delim || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case unicode.IsPrint(r):
			b.WriteRune(r)
		case r < 0x100:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x10000:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			fmt.Fprintf(&b, `\U%08x`, r)
		}
	}

	b.WriteRune(delim)

	return b.String()
}
