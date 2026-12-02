package main

import (
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
	"github.com/layrz-software/layrz-sdk/go/v4/reports"
)

// customDateFormat is the strftime pattern of the "Date custom" column.
const customDateFormat = "%d/%m/%Y %H:%M"

// dataTypesPage returns the page with one column per data type, a custom date format, a frozen header and a last
// row that overrides colours, alignment and weight.
func dataTypesPage() *reports.ReportPage {
	return &reports.ReportPage{
		Name: "Data types",
		Headers: boldHeaders("#1F4E78",
			"Text", "Integer", "Float", "Date", "Date custom", "Active", "Amount"),
		FreezeHeader: true,
		Rows: []reports.ReportRow{
			dataTypesRow("Truck 01", 42, 12.5, utc(time.January, 15, 8, 30, 0), true, 1234.5, "$"),
			dataTypesRow("Truck 02", 0, 0.125, utc(time.June, 30, 23, 59, 59), false, -250.75, "$"),
			dataTypesRow("Excavator", -7, 1000.0, utc(time.December, 1, 0, 0, 0), true, 99.99, "USD"),
			styledDataTypesRow(),
		},
	}
}

// dataTypesRow returns one row of the "Data types" page with every cell at its defaults. The instant is written
// twice, once with the default date format and once with customDateFormat.
func dataTypesRow(name string, integer int, float float64, at time.Time, active bool, amount float64, symbol string,
) reports.ReportRow {
	return row(
		text(name),
		cell(integer, reports.DataTypeInt),
		cell(float, reports.DataTypeFloat),
		cell(at, reports.DataTypeDatetime),
		reports.ReportCol{Content: at, DataType: reports.DataTypeDatetime, DatetimeFormat: customDateFormat},
		cell(active, reports.DataTypeBool),
		reports.ReportCol{Content: amount, DataType: reports.DataTypeCurrency, CurrencySymbol: symbol},
	)
}

// styledDataTypesRow returns the last row of the "Data types" page, where cells override the background colour, the
// alignment or the weight.
func styledDataTypesRow() reports.ReportRow {
	at := utc(time.March, 9, 7, 5, 4)

	return row(
		reports.ReportCol{Content: "Styled", DataType: reports.DataTypeStr, Color: "#FFF2CC",
			Align: enums.TextAlignmentCenter},
		reports.ReportCol{Content: 5, DataType: reports.DataTypeInt, Align: enums.TextAlignmentRight},
		reports.ReportCol{Content: 3.14159, DataType: reports.DataTypeFloat, Bold: true},
		reports.ReportCol{Content: at, DataType: reports.DataTypeDatetime, Color: "#000000"},
		reports.ReportCol{Content: at, DataType: reports.DataTypeDatetime, DatetimeFormat: customDateFormat,
			Color: "#C00000"},
		reports.ReportCol{Content: false, DataType: reports.DataTypeBool, Color: "#E2EFDA"},
		reports.ReportCol{Content: 10.0, DataType: reports.DataTypeCurrency, CurrencySymbol: "$",
			Align: enums.TextAlignmentRight, Bold: true},
	)
}

// groupedHeadersPage returns the page whose header is defined with HeaderRows only: Asset spans two rows, Speed and
// Fuel span two columns each. Headers is left unset so the engine derives it from the grid.
func groupedHeadersPage() *reports.ReportPage {
	return &reports.ReportPage{
		Name: "Grouped headers",
		HeaderRows: [][]reports.ReportHeader{
			{
				{Content: "Asset", Rowspan: 2, Bold: true},
				{Content: "Speed", Colspan: 2, Bold: true, Color: "#DDEBF7"},
				{Content: "Fuel", Colspan: 2, Bold: true, Color: "#FCE4D6"},
			},
			{
				{Content: "Max"}, {Content: "Avg"}, {Content: "Used"}, {Content: "Cost"},
			},
		},
		FreezeHeader: true,
		Rows: []reports.ReportRow{
			groupedRow("Truck 01", 88, 61.4, 120.5, 310.0),
			groupedRow("Truck 02", 95, 70.25, 98.0, 255.5),
			groupedRow("Excavator", 12, 6.5, 240.75, 640.0),
		},
	}
}

// groupedRow returns one row of the "Grouped headers" page.
func groupedRow(asset string, maxSpeed int, avgSpeed, fuelUsed, fuelCost float64) reports.ReportRow {
	return row(
		text(asset),
		cell(maxSpeed, reports.DataTypeInt),
		cell(avgSpeed, reports.DataTypeFloat),
		cell(fuelUsed, reports.DataTypeFloat),
		reports.ReportCol{Content: fuelCost, DataType: reports.DataTypeCurrency, CurrencySymbol: "$"},
	)
}

// compactRowsPage returns the page where detail rows are compact (hidden, outline level 1) and each trip ends with
// a bold, non-compact "Total" row that owns the outline group above it.
func compactRowsPage() *reports.ReportPage {
	return &reports.ReportPage{
		Name:    "Compact rows",
		Headers: boldHeaders("", "Trip", "Stop", "Minutes"),
		Rows: []reports.ReportRow{
			compactRow(text("Trip A"), text("Warehouse"), cell(12, reports.DataTypeInt)),
			compactRow(text("Trip A"), text("Port"), cell(35, reports.DataTypeInt)),
			totalRow("Trip A", 47),
			compactRow(text("Trip B"), text("Depot"), cell(8, reports.DataTypeInt)),
			compactRow(text("Trip B"), text("Customer"), cell(20, reports.DataTypeInt)),
			compactRow(text("Trip B"), text("Workshop"), cell(15, reports.DataTypeInt)),
			totalRow("Trip B", 43),
		},
	}
}

// totalRow returns the non-compact summary row of a trip, with every cell in bold.
func totalRow(trip string, minutes int) reports.ReportRow {
	return row(
		reports.ReportCol{Content: trip, DataType: reports.DataTypeStr, Bold: true},
		reports.ReportCol{Content: "Total", DataType: reports.DataTypeStr, Bold: true},
		reports.ReportCol{Content: minutes, DataType: reports.DataTypeInt, Bold: true},
	)
}
