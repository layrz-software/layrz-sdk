package lcl

import "fmt"

// syntaxError mirrors Python's SyntaxError text for compile-time problems.
type syntaxError struct {
	msg  string
	line int
}

// Error renders the message the way str(SyntaxError) does for code compiled from a string.
func (e *syntaxError) Error() string {
	return fmt.Sprintf("%s (<string>, line %d)", e.msg, e.line)
}

// unsupportedError reports valid Python that is outside the supported LCL expression subset.
type unsupportedError struct {
	what string
}

// Error describes the unsupported construct.
func (e *unsupportedError) Error() string {
	return "unsupported syntax: " + e.what
}

// keywords are the Python reserved words that cannot be used as names.
var keywords = map[string]bool{
	litFalse: true, litNone: true, litTrue: true, "and": true, "as": true, "assert": true, "async": true,
	"await": true, "break": true, "class": true, "continue": true, "def": true, "del": true, "elif": true,
	"else": true, "except": true, "finally": true, "for": true, "from": true, "global": true, "if": true,
	"import": true, "in": true, "is": true, "lambda": true, "nonlocal": true, "not": true, "or": true,
	"pass": true, "raise": true, "return": true, "try": true, "while": true, "with": true, "yield": true,
}
