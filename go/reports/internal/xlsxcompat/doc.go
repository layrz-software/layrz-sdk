// Package xlsxcompat ports, in pure Go, the string handling rules and the
// layout helpers of the Python xlsxwriter library that the Layrz report
// engine relies on, so the Go engine produces the same workbook semantics.
//
// This part of the package covers the xlsxwriter rules for strings written
// through Worksheet.write(): classifying a string as a plain string, blank,
// formula, array formula or URL (ClassifyString), preparing formulas with
// the "_xlfn." future-function prefixes (PrepareFormula), parsing and
// escaping hyperlinks (ParseURL), and the Excel string limits measured in
// UTF-16 code units (UTF16Len, TruncateString).
//
// The package must not import excelize or the reports package.
package xlsxcompat
