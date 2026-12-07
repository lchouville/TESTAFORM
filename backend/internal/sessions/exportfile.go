package sessions

import (
	"fmt"
	"io"

	"github.com/go-pdf/fpdf"
	"github.com/lchouville/testaform/backend/internal/dataio"
)

// writeSheetPDF draws the result sheet of one participant on an A4 page
// (core fonts, accents through the cp1252 translator).
// shortcut: plain layout, no logo nor league colours; dress it up when the
// official identity is provided.
func writeSheetPDF(w io.Writer, s Sheet) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetCompression(false) // small page, and the text stays checkable
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetTitle(tr("Fiche de résultats"), false)
	pdf.SetMargins(15, 15, 15)
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(0, 10, tr("Fiche de résultats"), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 14)
	pdf.CellFormat(0, 8, tr(s.Participant.FirstName+" "+s.Participant.LastName), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 11)
	pdf.CellFormat(0, 6, tr(s.Participant.Session), "", 1, "L", false, 0, "")
	if s.Stars != nil {
		pdf.CellFormat(0, 8, tr(fmt.Sprintf("Score global : %d / 5", *s.Stars)), "", 1, "L", false, 0, "")
	}
	pdf.Ln(4)

	for _, q := range s.Qualities {
		title := q.Name
		if q.Level != nil {
			title += " - " + q.Level.Label
		}
		pdf.SetFont("Helvetica", "B", 12)
		pdf.SetFillColor(230, 233, 245)
		pdf.CellFormat(0, 8, tr(title), "", 1, "L", true, 0, "")
		pdf.SetFont("Helvetica", "", 10)
		for _, t := range q.Tests {
			level := "hors barème"
			if t.Level != nil {
				level = t.Level.Label
			}
			line := fmt.Sprintf("%s : %s %s (%s)", t.Name, dataio.CellText(t.Performance), t.Unit, level)
			pdf.CellFormat(0, 6, tr(line), "", 1, "L", false, 0, "")
			if t.Recommendation != "" {
				pdf.SetTextColor(90, 90, 90)
				pdf.MultiCell(0, 5, tr(t.Recommendation), "", "L", false)
				pdf.SetTextColor(0, 0, 0)
			}
		}
		pdf.Ln(3)
	}
	return pdf.Output(w)
}
