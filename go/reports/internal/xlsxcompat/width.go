package xlsxcompat

// Constants of the xlsxwriter column-width model (Calibri 11, the default
// font): the widest digit is 7 pixels and every column has 5 pixels of padding.
const (
	maxDigitWidth = 7
	cellPadding   = 5
)

// ColumnWidth converts a width expressed in characters, as passed to
// xlsxwriter's Worksheet.set_column, into the width value xlsxwriter stores in
// the <col> element of the sheet XML.
//
// The conversion goes characters to whole pixels, which is where the rounding
// happens, and then pixels back to characters:
//
//	chars == 0      -> 0 pixels
//	0 < chars < 1   -> int(chars*(7+5) + 0.5) pixels
//	otherwise       -> int(chars*7 + 0.5) + 5 pixels
//	stored width    =  floor(pixels*256/7) / 256
//
// For example 4.8 becomes 5.5703125, so a caller that writes the result with
// excelize gets the exact value xlsxwriter would have written.
func ColumnWidth(chars float64) float64 {
	var pixels int
	switch {
	case chars == 0:
		pixels = 0
	case chars < 1:
		pixels = int(chars*float64(maxDigitWidth+cellPadding) + 0.5)
	default:
		pixels = int(chars*float64(maxDigitWidth)+0.5) + cellPadding
	}

	return float64(floorDiv(pixels*256, maxDigitWidth)) / 256.0
}

// floorDiv returns floor(a/b) for b > 0, matching Python's // operator.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && a < 0 {
		q--
	}

	return q
}
