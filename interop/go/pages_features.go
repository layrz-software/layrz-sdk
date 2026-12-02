package main

import "github.com/layrz-software/layrz-sdk/go/v4/reports"

// formulasPage returns the page that shows the conversions both engines apply to text: a formula, an http(s) URL and
// a mailto: link become a formula cell and hyperlinks, while ordinary text stays text.
func formulasPage() *reports.ReportPage {
	return &reports.ReportPage{
		Name:    "Formulas and links",
		Headers: boldHeaders("", "Kind", "Value"),
		Rows: []reports.ReportRow{
			row(text("Number a"), cell(10, reports.DataTypeInt)),
			row(text("Number b"), cell(32, reports.DataTypeInt)),
			row(text("Sum formula"), text("=SUM(B2:B3)")),
			row(text("Website"), text("https://layrz.com")),
			row(text("Mail"), text("mailto:support@layrz.com")),
			row(text("Plain text"), text("Not a formula")),
		},
	}
}

// lockedPage returns the page with one locked cell. A locked cell protects the whole sheet.
func lockedPage() *reports.ReportPage {
	return &reports.ReportPage{
		Name:    "Locked",
		Headers: boldHeaders("", "Field", "Value"),
		Rows: []reports.ReportRow{
			row(text("Editable"), text("Change me")),
			row(text("Locked"), reports.ReportCol{Content: "Protected", DataType: reports.DataTypeStr, Lock: true}),
		},
	}
}

// notePage returns a one-cell page used to probe the sheet-name rules: the page name is what is under test, the
// note is only a label. Names that collide case-insensitively get a numeric suffix, and long names with forbidden
// characters are cleaned and shortened.
func notePage(name, note string) *reports.ReportPage {
	return &reports.ReportPage{
		Name:    name,
		Headers: boldHeaders("", "Note"),
		Rows:    []reports.ReportRow{row(text(note))},
	}
}
