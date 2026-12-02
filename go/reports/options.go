package reports

import "time"

// ExportOptions configures Report.Write and Report.Export.
type ExportOptions struct {
	// Password protects the workbook with Office encryption. An empty password writes a plain, unencrypted workbook.
	//
	// The Go engine writes ECMA-376 Standard encryption (AES-128 with SHA-1), the scheme that is built into excelize.
	// The Python engine writes ECMA-376 Agile encryption (AES-256 with SHA-512) through msoffcrypto-tool. Each engine
	// opens the files of the other. A password longer than 255 UTF-16 code units is rejected with ErrPasswordTooLong
	// before anything is rendered or written. The password is never logged and never appears in an error message.
	Password string
	// Now returns the instant that stamps the file name built by Report.Export. It defaults to time.Now and exists so
	// the name is deterministic in tests. Report.Write does not use it.
	Now func() time.Time
}

// Warning is a non-fatal problem found while writing a workbook. The Python engine logs these; the Go engine returns
// them in Result so the caller decides what to do with them.
type Warning struct {
	// Page is the name of the report page the warning belongs to, or empty when it does not belong to a page.
	Page string
	// Row is the 1-based sheet row of the cell the warning is about, or 0 when it is not about a single cell.
	Row int
	// Col is the 1-based sheet column of the cell the warning is about, or 0 when it is not about a single cell. A
	// warning about a whole column has a Col and no Row.
	Col int
	// Message describes the problem.
	Message string
}

// Result is what a successful Write or Export reports besides the workbook itself.
type Result struct {
	// Warnings lists the non-fatal problems found, in the order they were found. It is empty when there were none.
	Warnings []Warning
}
