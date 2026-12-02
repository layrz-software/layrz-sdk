package reports

import (
	"encoding/json"
	"testing"
)

func TestDataTypeName(t *testing.T) {
	tests := map[ReportDataType]string{
		DataTypeStr:      "STR",
		DataTypeInt:      "INT",
		DataTypeFloat:    "FLOAT",
		DataTypeDatetime: "DATETIME",
		DataTypeBool:     "BOOL",
		DataTypeCurrency: "CURRENCY",
	}

	for dt, want := range tests {
		if got := dt.Name(); got != want {
			t.Errorf("%q.Name() = %q, want %q", dt, got, want)
		}
	}
}

func TestDataTypeJSON(t *testing.T) {
	for _, dt := range []ReportDataType{
		DataTypeStr, DataTypeInt, DataTypeFloat, DataTypeDatetime, DataTypeBool, DataTypeCurrency,
	} {
		data, err := json.Marshal(dt)
		if err != nil {
			t.Fatal(err)
		}

		var got ReportDataType
		if err := json.Unmarshal(data, &got); err != nil || got != dt {
			t.Errorf("round trip of %q = (%q, %v)", dt, got, err)
		}
	}

	for _, doc := range []string{`"decimal"`, `"STR"`, `""`, `null`, `1`} {
		var got ReportDataType
		if err := json.Unmarshal([]byte(doc), &got); err == nil {
			t.Errorf("Unmarshal(%s) succeeded, want an error", doc)
		}
	}
}

func TestFormatValues(t *testing.T) {
	if FormatMicrosoftExcel != "MICROSOFT_EXCEL" || FormatJSON != "JSON" || FormatPDF != "PDF" {
		t.Error("ReportFormat constants do not match the Python values")
	}
}
