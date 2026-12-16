package service

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"sekura/backend/internal/domain"
)

// GenerateNoticePDF renders a UU PDP notification draft and case metadata into a PDF document.
func GenerateNoticePDF(draft *domain.NoticeDraft, c *domain.Case) ([]byte, error) {
	if draft == nil {
		return nil, errors.New("draft wajib diisi")
	}
	if c == nil {
		return nil, errors.New("case wajib diisi")
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(18, 18, 18)
	pdf.SetAutoPageBreak(true, 18)
	pdf.AddPage()

	// Header banner
	pdf.SetFont("Helvetica", "B", 15)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(0, 9, "SEKURA - DOKUMEN NOTIFIKASI INSIDEN DATA PRIBADI", "", 1, "L", false, 0, "")

	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(71, 85, 105)
	pdf.CellFormat(0, 5, fmt.Sprintf("Dibuat pada: %s UTC | Status Kasus: %s | Prioritas: %s",
		time.Now().UTC().Format("2006-01-02 15:04:05"),
		strings.ToUpper(string(c.State)),
		strings.ToUpper(c.Priority),
	), "", 1, "L", false, 0, "")
	pdf.Ln(3)

	// Divider line
	pdf.SetDrawColor(203, 213, 225)
	pdf.Line(18, pdf.GetY(), 192, pdf.GetY())
	pdf.Ln(5)

	// Metadata table block
	writeMetaRow := func(label, value string) {
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetTextColor(30, 41, 59)
		pdf.CellFormat(46, 6, sanitizePDFText(label), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 9.5)
		pdf.SetTextColor(15, 23, 42)
		pdf.MultiCell(0, 6, sanitizePDFText(value), "", "L", false)
	}

	writeMetaRow("ID Kasus", c.ID)
	writeMetaRow("Judul Kasus", c.Title)
	writeMetaRow("ID Draf / Versi", fmt.Sprintf("%s (v%d)", draft.ID, draft.Version))
	writeMetaRow("Status Draf", strings.ToUpper(draft.Status))
	writeMetaRow("Penerima", fmt.Sprintf("%s (%s)", draft.RecipientAddr, draft.RecipientType))
	if c.KnownAt != nil {
		writeMetaRow("Waktu Diketahui", c.KnownAt.UTC().Format(time.RFC3339))
	} else {
		writeMetaRow("Waktu Diketahui", "belum diketahui")
	}
	if c.DeadlineAt != nil {
		writeMetaRow("Batas 72 Jam (UU PDP)", c.DeadlineAt.UTC().Format(time.RFC3339))
	}
	writeMetaRow("SHA-256 Content Hash", draft.ContentHash)
	pdf.Ln(4)

	// Subject
	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetTextColor(15, 23, 42)
	pdf.MultiCell(0, 6, "Subjek: "+sanitizePDFText(draft.Subject), "", "L", false)
	pdf.Ln(3)

	// Body markdown rendered as clean readable text lines
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(30, 41, 59)
	for _, rawLine := range strings.Split(draft.BodyMarkdown, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			pdf.Ln(3)
			continue
		}
		if strings.HasPrefix(line, "#") {
			heading := strings.TrimSpace(strings.TrimLeft(line, "#"))
			pdf.SetFont("Helvetica", "B", 11)
			pdf.MultiCell(0, 6, sanitizePDFText(heading), "", "L", false)
			pdf.SetFont("Helvetica", "", 10)
			continue
		}
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			item := "  - " + strings.TrimSpace(line[2:])
			pdf.MultiCell(0, 5.5, sanitizePDFText(item), "", "L", false)
			continue
		}
		pdf.MultiCell(0, 5.5, sanitizePDFText(line), "", "L", false)
	}

	if len(draft.EvidenceRefs) > 0 {
		pdf.Ln(4)
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.CellFormat(0, 6, "Referensi Bukti:", "", 1, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 9)
		for _, ref := range draft.EvidenceRefs {
			pdf.MultiCell(0, 5, "  - "+sanitizePDFText(ref), "", "L", false)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("gagal menghasilkan PDF: %w", err)
	}
	return buf.Bytes(), nil
}

func sanitizePDFText(s string) string {
	replacer := strings.NewReplacer(
		"\u2014", "-",
		"\u2013", "-",
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", "\"",
		"\u201d", "\"",
		"\u2022", "-",
		"**", "",
		"`", "",
	)
	cleaned := replacer.Replace(s)
	var b strings.Builder
	b.Grow(len(cleaned))
	for _, r := range cleaned {
		if r >= 32 && r <= 255 || r == '\n' || r == '\t' {
			b.WriteRune(r)
		} else {
			b.WriteByte('?')
		}
	}
	return b.String()
}
