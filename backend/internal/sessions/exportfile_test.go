package sessions

import (
	"bytes"
	"strings"
	"testing"
)

func TestSheetPDF(t *testing.T) {
	stars := 4
	sheet := Sheet{Stars: &stars, Qualities: []SheetQuality{{
		Name: "Endurance", Level: &SheetLevel{Label: "Bien", Order: 3},
		Tests: []SheetTest{{Name: "Course navette", Performance: 820, Unit: "m", Level: &SheetLevel{Label: "Bien", Order: 3}, Recommendation: "Continuer à progresser"}},
	}}}
	sheet.Participant.FirstName, sheet.Participant.LastName, sheet.Participant.Session = "Éloïse", "Martin", "Détection U14"
	var b bytes.Buffer
	if err := writeSheetPDF(&b, sheet); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.HasPrefix(out, "%PDF-") {
		t.Fatal("not a PDF")
	}
	for _, want := range []string{"Martin", "Course navette", "820", "Endurance"} {
		if !strings.Contains(out, want) {
			t.Errorf("PDF lacks %q", want)
		}
	}
}
