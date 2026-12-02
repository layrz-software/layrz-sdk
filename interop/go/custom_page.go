package main

import (
	"fmt"

	"github.com/layrz-software/layrz-sdk/go/v4/reports"
	"github.com/xuri/excelize/v2"
)

// customPage returns the page whose sheet is written directly with the excelize API. It holds the same cells, at the
// same addresses, as the page the Python program builds with xlsxwriter. Only the column widths differ, because the
// two engines fit them with different algorithms.
func customPage() *reports.CustomReportPage {
	return &reports.CustomReportPage{Name: "Custom page", Builder: buildCustomSheet}
}

// buildCustomSheet writes the custom page: a merged bold title, a bold header row, two data rows and a total
// formula. The report engine fits the column widths after it returns.
func buildCustomSheet(f *excelize.File, sheet string) error {
	// The font carries the theme text colour (theme index 1), which is what xlsxwriter writes for a bold format. Without
	// it excelize writes an empty colour element.
	theme := 1
	bold, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Family: "Calibri", Size: 11, ColorTheme: &theme},
	})
	if err != nil {
		return fmt.Errorf("create bold style: %w", err)
	}

	if err := writeTitle(f, sheet, bold); err != nil {
		return err
	}

	cells := []struct {
		addr  string
		value any
	}{
		{"A2", "Item"}, {"B2", "Quantity"}, {"C2", "Unit price"},
		{"A3", "Sensor"}, {"B3", 4}, {"C3", 19.5},
		{"A4", "Gateway"}, {"B4", 2}, {"C4", 149},
		{"A5", "Total units"},
	}

	for _, c := range cells {
		if err := f.SetCellValue(sheet, c.addr, c.value); err != nil {
			return fmt.Errorf("set %s: %w", c.addr, err)
		}
	}

	if err := f.SetCellStyle(sheet, "A2", "C2", bold); err != nil {
		return fmt.Errorf("style header row: %w", err)
	}

	if err := f.SetCellFormula(sheet, "B5", "SUM(B3:B4)"); err != nil {
		return fmt.Errorf("set formula B5: %w", err)
	}

	return nil
}

// writeTitle writes the title in A1, merges A1:C1 and applies the style to all three cells of the range.
func writeTitle(f *excelize.File, sheet string, style int) error {
	if err := f.SetCellValue(sheet, "A1", "Custom page built with the native library"); err != nil {
		return fmt.Errorf("set A1: %w", err)
	}

	if err := f.MergeCell(sheet, "A1", "C1"); err != nil {
		return fmt.Errorf("merge A1:C1: %w", err)
	}

	if err := f.SetCellStyle(sheet, "A1", "C1", style); err != nil {
		return fmt.Errorf("style A1:C1: %w", err)
	}

	return nil
}
