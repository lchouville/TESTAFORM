package dataio

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"io"
	"strings"
	"testing"
)

var testHeader = []any{"Nom", "Prénom", "Performance"}

func TestWriteCSVHasBOMAndNeutralisesFormulas(t *testing.T) {
	var b bytes.Buffer
	rows := [][]any{testHeader, {"=HYPERLINK(\"x\")", "+Ada", 12.5}, {"Dupont", "Léa", nil}}
	if err := WriteCSV(&b, rows); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("\xEF\xBB\xBF")) {
		t.Error("missing UTF-8 BOM (Excel would garble accents)")
	}
	cr := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(b.Bytes(), []byte("\xEF\xBB\xBF"))))
	cr.Comma = ';'
	got, err := cr.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got[1][0] != "'=HYPERLINK(\"x\")" || got[1][1] != "'+Ada" {
		t.Errorf("formula cells must be neutralised: %q", got[1])
	}
	if got[1][2] != "12.5" || got[2][1] != "Léa" || got[2][2] != "" {
		t.Errorf("rows = %q", got)
	}
}

func TestWriteXLSXIsAZipWithEscapedTextAndNumbers(t *testing.T) {
	var b bytes.Buffer
	if err := WriteXLSX(&b, "Résultats", [][]any{testHeader, {"A&B <c>", "=SUM(1)", 12.5}, {"x", nil, 3.0}}); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		files[f.Name] = string(data)
	}
	for _, name := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml", "xl/worksheets/sheet1.xml"} {
		if files[name] == "" {
			t.Errorf("missing %s", name)
		}
	}
	sheet := files["xl/worksheets/sheet1.xml"]
	for _, want := range []string{"A&amp;B &lt;c&gt;", `<c r="C2"><v>12.5</v></c>`, `t="inlineStr"`, "=SUM(1)"} {
		if !strings.Contains(sheet, want) {
			t.Errorf("sheet lacks %q", want)
		}
	}
	if !strings.Contains(files["xl/workbook.xml"], `name="Résultats"`) {
		t.Error("sheet name missing")
	}
}

func TestColumnName(t *testing.T) {
	for n, want := range map[int]string{0: "A", 1: "B", 25: "Z", 26: "AA", 27: "AB"} {
		if got := columnName(n); got != want {
			t.Errorf("columnName(%d) = %s, want %s", n, got, want)
		}
	}
}
