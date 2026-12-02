package reports

// ReportFormat names an export format of a report.
//
// Only FormatMicrosoftExcel and FormatJSON have an exporter. FormatPDF is declared for parity with the Python
// engine, where it is not implemented either.
type ReportFormat string

const (
	// FormatMicrosoftExcel is the Microsoft Excel (.xlsx) format.
	FormatMicrosoftExcel ReportFormat = "MICROSOFT_EXCEL"
	// FormatJSON is the JSON format.
	FormatJSON ReportFormat = "JSON"
	// FormatPDF is declared but has no exporter.
	FormatPDF ReportFormat = "PDF"
)
