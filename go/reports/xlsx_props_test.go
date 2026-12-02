package reports

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// xlsxpOpen opens a workbook from its bytes.
func xlsxpOpen(t *testing.T, data []byte) *excelize.File {
	t.Helper()

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = f.Close() })

	return f
}

// The document and application properties are the ones the Python engine writes, not the excelize defaults.
func TestWriteSetsTheDocumentProperties(t *testing.T) {
	at := time.Date(2026, 12, 1, 23, 53, 5, 999, time.FixedZone("BOT", -4*3600))
	data, _ := xlsxwWrite(t, xlsxwSimple("Trips"), ExportOptions{Now: func() time.Time { return at }})
	f := xlsxpOpen(t, data)

	doc, err := f.GetDocProps()
	if err != nil {
		t.Fatal(err)
	}

	if doc.Title != "enc" || doc.Creator != XLSXAuthor || doc.LastModifiedBy != XLSXAuthor {
		t.Errorf("title, creator, last modified by = %q, %q, %q", doc.Title, doc.Creator, doc.LastModifiedBy)
	}

	if want := "2026-12-02T03:53:05Z"; doc.Created != want || doc.Modified != want {
		t.Errorf("created, modified = %q, %q, want %q (UTC, to the second)", doc.Created, doc.Modified, want)
	}

	app, err := f.GetAppProps()
	if err != nil {
		t.Fatal(err)
	}

	if app.Application != "Microsoft Excel" || app.AppVersion != "12.0000" {
		t.Errorf("application = %q %q", app.Application, app.AppVersion)
	}
}

// Without a clock the properties record the current time.
func TestWriteStampsThePropertiesWithTheCurrentTime(t *testing.T) {
	before := time.Now().UTC().Truncate(time.Second)
	data, _ := xlsxwWrite(t, xlsxwSimple("Trips"), ExportOptions{})
	after := time.Now().UTC()

	doc, err := xlsxpOpen(t, data).GetDocProps()
	if err != nil {
		t.Fatal(err)
	}

	created, err := time.Parse(time.RFC3339, doc.Created)
	if err != nil {
		t.Fatalf("created %q: %v", doc.Created, err)
	}

	if created.Before(before) || created.After(after) {
		t.Errorf("created = %v, want between %v and %v", created, before, after)
	}
}

// An encrypted workbook keeps its properties once decrypted.
func TestWriteEncryptedKeepsTheDocumentProperties(t *testing.T) {
	data, _ := xlsxwWrite(t, xlsxwSimple("Trips"), ExportOptions{Password: "Passw0rd"})

	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{Password: "Passw0rd"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	doc, err := f.GetDocProps()
	if err != nil {
		t.Fatal(err)
	}

	if doc.Creator != XLSXAuthor || doc.Title != "enc" {
		t.Errorf("creator, title = %q, %q", doc.Creator, doc.Title)
	}
}

// Export reads the clock once: the file name and the properties carry the same instant.
func TestExportStampsTheNameAndThePropertiesAlike(t *testing.T) {
	calls := 0
	clock := func() time.Time {
		calls++

		return time.UnixMilli(1_796_184_033_460 + int64(calls)*1_000)
	}

	path, _, err := xlsxwSimple("Trips").Export(t.TempDir(), ExportOptions{Now: clock})
	if err != nil {
		t.Fatal(err)
	}

	if calls != 1 {
		t.Errorf("clock called %d times, want 1", calls)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	doc, err := xlsxpOpen(t, data).GetDocProps()
	if err != nil {
		t.Fatal(err)
	}

	ms, err := strconv.ParseInt(strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "enc_"), ".xlsx"), 10, 64)
	if err != nil {
		t.Fatalf("file name %q: %v", filepath.Base(path), err)
	}

	if want := time.UnixMilli(ms).UTC().Format(xlsxPropsTime); doc.Created != want {
		t.Errorf("created = %q, want %q from the file name", doc.Created, want)
	}
}
