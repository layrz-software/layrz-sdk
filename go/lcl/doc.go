// Package lcl is a Go port of the Layrz Compute Language (LCL) engine.
//
// LCL scripts are Python expressions that call a fixed set of LCL functions (GET_PARAM, SUM, IF, ...). The Python
// SDK evaluates them with eval() and returns json.dumps(result). This package reproduces that contract without a
// Python interpreter: it parses a Python expression subset, evaluates it with Python value semantics (None, bool,
// arbitrary precision int, float, str, list, dict) and serializes the outcome exactly like json.dumps.
//
// The entry points are New(Input).Perform for native callers and PerformJSON for the C ABI adapter in go/cabi.
//
// # Supported expression subset
//
// Literals (ints, floats, strings with Python escapes, True/False/None, list displays), calls to LCL functions,
// the bare names payload, sensors, previous_sensors, asset_constants and custom_fields, unary - + ~ not, binary
// + - * / // % ** & | ^ << >>, chained comparisons (== != < <= > >= in not in is is not), and/or with Python
// operand-returning semantics, and the conditional expression. Anything else (attribute access, subscripts,
// lambdas, comprehensions, builtins, keyword arguments) yields an error result.
//
// # Known deviations from CPython
//
//   - Python builtins such as len() are not exposed; they produce a NameError result.
//   - REGEX uses Go's RE2 engine behind a translation layer: look-around, back-references and other
//     Python-only syntax produce an error result, and non-trivial error texts differ from re.error.
//   - Lone surrogate code points cannot be represented in Go strings and become U+FFFD.
//   - Operator % on a str (printf-style formatting) is not supported.
//   - Complex results (for example (-8) ** 0.5) fail immediately with the json.dumps error text.
//   - SyntaxError texts are reproduced for the common cases only; other syntax problems use a generic message.
//   - \N{name} escapes in string literals are not supported.
package lcl
