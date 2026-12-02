package main

import (
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/reports"
)

// reportName is the name of the sample report.
const reportName = "Layrz interop report"

// BuildReport assembles the sample report: nine pages that between them exercise the data types, grouped headers,
// compact rows, formulas and links, locked cells, the sheet-name rules and a custom page. Everything a field leaves
// at its zero value uses the engine default.
func BuildReport() reports.Report {
	return reports.Report{
		Name: reportName,
		Pages: []reports.Page{
			dataTypesPage(),
			groupedHeadersPage(),
			compactRowsPage(),
			formulasPage(),
			lockedPage(),
			notePage("Summary", "First page named Summary"),
			notePage("summary", "Same name in lower case, renamed with a numeric suffix"),
			notePage("Fleet: weekly/monthly overview (2026)", "Long name with forbidden characters, cleaned and shortened"),
			customPage(),
		},
	}
}

// boldHeader returns a bold header cell with the given background colour (empty for the default).
func boldHeader(content, color string) reports.ReportHeader {
	return reports.ReportHeader{Content: content, Color: color, Bold: true}
}

// boldHeaders returns one bold header per name, all with the same background colour.
func boldHeaders(color string, names ...string) []reports.ReportHeader {
	out := make([]reports.ReportHeader, len(names))
	for i, n := range names {
		out[i] = boldHeader(n, color)
	}

	return out
}

// cell returns a cell holding content with the given data type and every other field at its default.
func cell(content any, dt reports.ReportDataType) reports.ReportCol {
	return reports.ReportCol{Content: content, DataType: dt}
}

// text returns a plain text cell.
func text(content string) reports.ReportCol {
	return cell(content, reports.DataTypeStr)
}

// row returns a non-compact row made of the given cells.
func row(cells ...reports.ReportCol) reports.ReportRow {
	return reports.ReportRow{Content: cells}
}

// compactRow returns a compact row (hidden and grouped under the next non-compact row) made of the given cells.
func compactRow(cells ...reports.ReportCol) reports.ReportRow {
	return reports.ReportRow{Content: cells, Compact: true}
}

// reportYear is the year of every date in the report.
const reportYear = 2026

// utc returns the UTC instant of the given date and time in reportYear. Both engines require UTC times for the
// report to be identical.
func utc(month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(reportYear, month, day, hour, minute, second, 0, time.UTC)
}
