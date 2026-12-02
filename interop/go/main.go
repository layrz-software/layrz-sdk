// Command interop builds a fixed sample report through the public API of the Layrz Go report package and writes it
// to disk in three variants: a plain XLSX workbook, a password-protected XLSX workbook and the JSON export.
//
// It is the Go half of a manual test bench. The Python half builds the same report with the Python SDK, so the files
// of both engines can be opened side by side (notably in Microsoft Excel) or compared automatically. It is also a
// small end-to-end example of the report API: BuildReport describes the report, and Report.Export and
// Report.ExportJSON render it.
//
// Usage:
//
//	go run . <output directory>
//
// The directory is created when it does not exist, and files of the same name are overwritten. The password of the
// protected workbook is read from the LAYRZ_INTEROP_PASSWORD environment variable and defaults to "layrz-interop",
// which is a test value and not a secret. The password is never printed.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/layrz-software/layrz-sdk/go/v4/reports"
)

const (
	// passwordEnv names the environment variable that overrides the password of the protected workbook.
	passwordEnv = "LAYRZ_INTEROP_PASSWORD"
	// defaultPassword is the test password used when passwordEnv is unset or empty.
	defaultPassword = "layrz-interop"

	// plainName is the file name of the unprotected workbook.
	plainName = "go_report.xlsx"
	// protectedName is the file name of the password-protected workbook.
	protectedName = "go_report_protected.xlsx"
	// jsonName is the file name of the JSON export.
	jsonName = "go_report.json"
)

// errUsage is returned when the command line does not have exactly one argument.
var errUsage = errors.New("usage: go run . <output directory>")

// main runs the program and turns an error into a message on stderr and a non-zero exit status.
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run validates the arguments, prepares the output directory and writes the three files.
func run(args []string) error {
	if len(args) != 1 {
		return errUsage
	}

	dir, err := filepath.Abs(args[0])
	if err != nil {
		return fmt.Errorf("resolve output directory: %w", err)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	report := BuildReport()

	// Each export is renamed before the next one starts: Export names its file after the current millisecond, so two
	// exports in a row could otherwise collide.
	if err := exportXLSX(report, dir, plainName, ""); err != nil {
		return err
	}

	if err := exportXLSX(report, dir, protectedName, password()); err != nil {
		return err
	}

	return exportJSON(report, filepath.Join(dir, jsonName))
}

// password returns the password for the protected workbook: the value of LAYRZ_INTEROP_PASSWORD, or the default when
// the variable is unset or empty (an empty password would silently produce an unprotected file).
func password() string {
	if p := os.Getenv(passwordEnv); p != "" {
		return p
	}

	return defaultPassword
}

// exportXLSX exports the report to dir with Report.Export, then renames the timestamped file to name. An empty
// password writes a plain workbook. Warnings returned by the engine are printed to stderr; none is expected.
func exportXLSX(report reports.Report, dir, name, password string) error {
	path, res, err := report.Export(dir, reports.ExportOptions{Password: password})
	if err != nil {
		return fmt.Errorf("export %s: %w", name, err)
	}

	for _, w := range res.Warnings {
		fmt.Fprintf(os.Stderr, "warning: %s: page %q row %d col %d: %s\n", name, w.Page, w.Row, w.Col, w.Message)
	}

	target := filepath.Join(dir, name)
	if err := os.Rename(path, target); err != nil {
		return fmt.Errorf("rename %s to %s: %w", path, name, err)
	}

	fmt.Println(target)

	return nil
}

// exportJSON writes the JSON export of the report to path: UTF-8, two-space indent, a trailing newline, and no
// escaping of <, > and &, so the file can be diffed against the one the Python SDK writes once both are parsed.
func exportJSON(report reports.Report, path string) error {
	doc, err := report.ExportJSON("")
	if err != nil {
		return fmt.Errorf("export JSON: %w", err)
	}

	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")

	// Encode appends the trailing newline.
	if err := enc.Encode(doc); err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}

	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	fmt.Println(path)

	return nil
}
