package reports

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// xlsxwIsZip reports whether data is a zip archive, which is what a plain xlsx is.
func xlsxwIsZip(data []byte) bool {
	_, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))

	return err == nil
}

// xlsxwIsOLE reports whether data starts with the signature of an OLE compound file, the container of an encrypted
// workbook.
func xlsxwIsOLE(data []byte) bool {
	return bytes.HasPrefix(data, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1})
}

func TestEncryptWorkbookEmptyPasswordIsPlain(t *testing.T) {
	raw := []byte("not even a workbook")

	got, err := encryptWorkbook(raw, "")
	if err != nil || !bytes.Equal(got, raw) {
		t.Errorf("encryptWorkbook = %q, %v, want the input unchanged", got, err)
	}

	data, _ := xlsxwWrite(t, xlsxwSimple("Trips"), ExportOptions{})
	if !xlsxwIsZip(data) || xlsxwIsOLE(data) {
		t.Error("an empty password must give a plain zip")
	}
}

func TestWriteEncryptedRoundTrip(t *testing.T) {
	for name, password := range map[string]string{
		"ascii":     "Passw0rd",
		"non ascii": "contraseña€日本",
		"astral":    "pass\U0001F512word",
		"maximum":   strings.Repeat("a", 255),
	} {
		t.Run(name, func(t *testing.T) {
			data, _ := xlsxwWrite(t, xlsxwSimple("Trips"), ExportOptions{Password: password})

			if xlsxwIsZip(data) || !xlsxwIsOLE(data) {
				t.Fatal("an encrypted workbook must be an OLE container, not a zip")
			}

			f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{Password: password})
			if err != nil {
				t.Fatalf("open with the password: %v", err)
			}

			defer func() { _ = f.Close() }()

			if got, _ := f.GetCellValue("Trips", "A2"); got != "hello" {
				t.Errorf("A2 = %q, want hello", got)
			}
		})
	}
}

func TestWriteEncryptedWrongPasswordFails(t *testing.T) {
	data, _ := xlsxwWrite(t, xlsxwSimple("Trips"), ExportOptions{Password: "Passw0rd"})

	for _, wrong := range []string{"wrong", "passw0rd", "Passw0rd "} {
		_, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{Password: wrong})
		if !errors.Is(err, excelize.ErrWorkbookPassword) {
			t.Errorf("password %q: error = %v, want ErrWorkbookPassword", wrong, err)
		}
	}

	if _, err := excelize.OpenReader(bytes.NewReader(data)); err == nil {
		t.Error("opening without a password must fail")
	}
}

func TestEncryptWorkbookWritesStandardEncryption(t *testing.T) {
	data, _ := xlsxwWrite(t, xlsxwSimple("Trips"), ExportOptions{Password: "x"})

	// The EncryptionInfo stream of the Standard scheme starts with version 3.2, Agile with 4.4.
	if !bytes.Contains(data, []byte{0x03, 0x00, 0x02, 0x00, 0x24, 0x00, 0x00, 0x00}) {
		t.Error("EncryptionInfo does not carry the Standard 3.2 version header")
	}
}

func TestPasswordLimit(t *testing.T) {
	tests := []struct {
		name     string
		password string
		tooLong  bool
	}{
		{"255 ascii units", strings.Repeat("a", 255), false},
		{"256 ascii units", strings.Repeat("a", 256), true},
		{"127 astral is 254 units", strings.Repeat(xlsxwAstral, 127), false},
		{"128 astral is 256 units", strings.Repeat(xlsxwAstral, 128), true},
		{"255 two-byte runes", strings.Repeat("ñ", 255), false},
		{"256 two-byte runes", strings.Repeat("ñ", 256), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer

			_, err := xlsxwSimple("Trips").Write(&buf, ExportOptions{Password: tc.password})
			if got := errors.Is(err, ErrPasswordTooLong); got != tc.tooLong {
				t.Fatalf("Write error = %v, want too long = %v", err, tc.tooLong)
			}

			if tc.tooLong && buf.Len() != 0 {
				t.Errorf("wrote %d bytes for a password that is too long", buf.Len())
			}

			if _, err := encryptWorkbook(nil, tc.password); errors.Is(err, ErrPasswordTooLong) != tc.tooLong {
				t.Errorf("encryptWorkbook error = %v, want too long = %v", err, tc.tooLong)
			}
		})
	}
}

func TestPasswordIsCheckedBeforeRendering(t *testing.T) {
	built := false
	page := &CustomReportPage{Name: "P", Builder: func(*excelize.File, string) error {
		built = true

		return nil
	}}

	_, err := Report{Name: "r", Pages: []Page{page}}.Write(&bytes.Buffer{}, ExportOptions{Password: strings.Repeat("a", 256)})
	if !errors.Is(err, ErrPasswordTooLong) {
		t.Fatalf("error = %v, want ErrPasswordTooLong", err)
	}

	if built {
		t.Error("the builder ran although the password was rejected")
	}
}

func TestPasswordNeverAppearsInAnError(t *testing.T) {
	password := strings.Repeat("S3cr3t", 50)

	_, err := xlsxwSimple("Trips").Write(&bytes.Buffer{}, ExportOptions{Password: password})
	if err == nil || strings.Contains(err.Error(), "S3cr3t") {
		t.Errorf("error = %v, want one that does not contain the password", err)
	}
}
