package reports

import (
	"fmt"
	"regexp"

	"github.com/xuri/excelize/v2"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// Colours of the text the exporter picks for a background, and the font every cell uses.
const (
	xlsxTextBlack = "000000"
	xlsxTextWhite = "FFFFFF"
	// xlsxBorderColor is the border colour; xlsxwriter writes the automatic colour, which renders as black.
	xlsxBorderColor = "000000"
	xlsxFontName    = "Calibri"
	xlsxFontSize    = 11
)

// xlsxHexColor matches the only colour form xlsxwriter accepts for a fill.
var xlsxHexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// xlsxStyleKey identifies a cell style: everything that varies between the cells of a report.
type xlsxStyleKey struct {
	align  enums.TextAlignment
	color  string
	bold   bool
	numFmt string
}

// xlsxStyles creates the styles of a workbook and caches them, so every distinct style is created once.
type xlsxStyles struct {
	file *excelize.File
	ids  map[xlsxStyleKey]int
}

// newXlsxStyles returns an empty style cache for f.
func newXlsxStyles(f *excelize.File) *xlsxStyles {
	return &xlsxStyles{file: f, ids: make(map[xlsxStyleKey]int)}
}

// id returns the style for a cell with the given alignment, background colour, weight and number format. The format
// "" is General. The text is black or white depending on the background, the font is Calibri 11, every border is
// thin and the text is centred vertically, like the Python exporter.
//
// It fails when the colour is not "#RRGGBB", where Python raises a ValueError.
func (s *xlsxStyles) id(align enums.TextAlignment, color string, bold bool, numFmt string) (int, error) {
	key := xlsxStyleKey{align: align, color: color, bold: bold, numFmt: numFmt}
	if id, ok := s.ids[key]; ok {
		return id, nil
	}

	style, err := xlsxBuildStyle(key)
	if err != nil {
		return 0, err
	}

	id, err := s.file.NewStyle(style)
	if err != nil {
		return 0, fmt.Errorf("create style: %w", err)
	}

	s.ids[key] = id

	return id, nil
}

// xlsxBuildStyle turns a style key into the excelize style that implements it.
func xlsxBuildStyle(key xlsxStyleKey) (*excelize.Style, error) {
	black, err := xlsxcompat.UseBlack(key.color)
	if err != nil {
		return nil, fmt.Errorf("color %q: %w", key.color, err)
	}

	if !xlsxHexColor.MatchString(key.color) {
		return nil, fmt.Errorf("color %q: %w: must be #RRGGBB", key.color, xlsxcompat.ErrInvalidColor)
	}

	text := xlsxTextWhite
	if black {
		text = xlsxTextBlack
	}

	// The border colour must be explicit: without it excelize writes <color rgb="FF"/>, which is not a valid aRGB value.
	thin := func(side string) excelize.Border {
		return excelize.Border{Type: side, Style: 1, Color: xlsxBorderColor}
	}
	style := &excelize.Style{
		Font:      &excelize.Font{Family: xlsxFontName, Size: xlsxFontSize, Bold: key.bold, Color: text},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{key.color}},
		Border:    []excelize.Border{thin("left"), thin("right"), thin("top"), thin("bottom")},
		Alignment: &excelize.Alignment{Horizontal: string(key.align), Vertical: "center"},
	}

	if key.numFmt != "" {
		style.CustomNumFmt = &key.numFmt
	}

	return style, nil
}
