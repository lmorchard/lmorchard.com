// Command resume-builder renders data/resume.json into a single-column,
// ATS-parsable PDF.
//
// Design rules, in order of importance:
//
//   - One text flow. No columns, no tables, no text boxes, no header/footer
//     regions. Parsers often discard absolutely-positioned or repeated page
//     furniture, so every word lives in the body flow.
//   - Standard section headings, spelled the way parsers look for them.
//   - Base-14 fonts (Helvetica) with no embedding games, no ligatures, no
//     small caps. Text goes through a WinAnsi translator so bytes in the file
//     match the character codes a parser maps back.
//   - Each job is ONE line: "Title, Company, Location (2019 - 2023)". Splitting
//     employer and dates onto separate lines is what makes parsers pair them
//     wrongly.
//   - Real bullet glyphs inside the sentence's text run, not drawn shapes.
//
// The output is deliberately plain. A human-facing version, if wanted later,
// belongs in a second renderer over the same JSON.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"lmorchard.com/pkg/resume"
)

const (
	pageWidth  = 612.0 // US Letter, points
	marginX    = 50.0
	marginTop  = 42.0
	marginBot  = 42.0

	bodyPt    = 9.5
	bodyLead  = 11.6
	namePt    = 18.0
	contactPt = 9.0
	h1Pt      = 10.5
	jobGap    = 5.0

	grayDark = 25
	grayMid  = 105

	bulletGlyph = "\u2022 "
)

// translator maps UTF-8 to the WinAnsi codes the core fonts actually use.
// Without it a bullet is written as three raw UTF-8 bytes and extracts as
// mojibake.
var translator func(string) string

func main() {
	inPath := flag.String("in", "data/resume.json", "path to resume.json")
	outPath := flag.String("out", "dist/resume.pdf", "path to write the PDF")
	flag.Parse()

	r, err := resume.Load(*inPath)
	if err != nil {
		fatal(err)
	}
	if errs := r.Validate(); len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "resume.json: %v\n", e)
		}
		os.Exit(1)
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		fatal(fmt.Errorf("create output dir: %w", err))
	}

	doc := newDocument()
	render(doc, r)
	if err := doc.OutputFileAndClose(*outPath); err != nil {
		fatal(fmt.Errorf("write pdf: %w", err))
	}
	fmt.Printf("resume built: %s\n", *outPath)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "resume-builder: %v\n", err)
	os.Exit(1)
}

func newDocument() *fpdf.Fpdf {
	doc := fpdf.New("P", "pt", "Letter", "")
	doc.SetMargins(marginX, marginTop, marginX)
	doc.SetAutoPageBreak(true, marginBot)
	doc.SetTitle("Les Orchard - Resume", true)
	doc.SetAuthor("Les Orchard", true)
	doc.SetCreator("lmorchard.com resume-builder", true)
	doc.SetSubject("Resume", true)
	// Fixed timestamps so the same resume.json always produces a byte-identical
	// PDF. Without this every build dirties the committed resume.pdf.
	stamp := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	doc.SetCreationDate(stamp)
	doc.SetModificationDate(stamp)
	translator = doc.UnicodeTranslatorFromDescriptor("")
	doc.AddPage()
	return doc
}

// --- primitives -------------------------------------------------------------

func setColor(doc *fpdf.Fpdf, v int) {
	doc.SetTextColor(v, v, v)
}

func bodyStyle(doc *fpdf.Fpdf) {
	doc.SetFont("Helvetica", "", bodyPt)
	setColor(doc, grayDark)
}

func contentWidth() float64 {
	return pageWidth - 2*marginX
}

// text writes a wrapped block at the current cursor position and advances it.
func text(doc *fpdf.Fpdf, s string) {
	doc.MultiCell(contentWidth(), bodyLead, translator(s), "", "L", false)
}

// heading writes an uppercase section heading with a hairline rule beneath.
func heading(doc *fpdf.Fpdf, title string) {
	space(doc, 9)
	doc.SetFont("Helvetica", "B", h1Pt)
	setColor(doc, grayDark)
	doc.CellFormat(contentWidth(), 12, translator(strings.ToUpper(title)), "", 1, "L", false, 0, "")
	y := doc.GetY() + 1.5
	doc.SetDrawColor(grayMid, grayMid, grayMid)
	doc.SetLineWidth(0.5)
	doc.Line(marginX, y, pageWidth-marginX, y)
	doc.SetY(y + 5)
	bodyStyle(doc)
}

func space(doc *fpdf.Fpdf, pts float64) {
	doc.SetY(doc.GetY() + pts)
}

// bullet writes a hanging-indent bullet item. The glyph lives in the same text
// run as its sentence so extractors see "- text", not an orphan mark.
func bullet(doc *fpdf.Fpdf, s string) {
	doc.SetX(marginX + 4)
	doc.MultiCell(contentWidth()-4, bodyLead, translator(bulletGlyph+s), "", "L", false)
}

// --- sections ---------------------------------------------------------------

func render(doc *fpdf.Fpdf, r *resume.Resume) {
	renderHeader(doc, r)

	if strings.TrimSpace(r.Basics.Summary) != "" {
		heading(doc, "Summary")
		text(doc, r.Basics.Summary)
	}

	if len(r.Skills) > 0 {
		heading(doc, "Skills")
		for _, s := range r.Skills {
			bullet(doc, s.Name+": "+strings.Join(s.Keywords, ", "))
		}
	}

	if len(r.Work) > 0 {
		heading(doc, "Experience")
		for i := range r.Work {
			renderWork(doc, &r.Work[i])
		}
	}

	if len(r.Education) > 0 {
		heading(doc, "Education")
		for i := range r.Education {
			renderEducation(doc, &r.Education[i])
		}
	}

	if len(r.Publications) > 0 {
		heading(doc, "Publications")
		for i := range r.Publications {
			bullet(doc, publicationLine(&r.Publications[i]))
		}
	}
}

func renderHeader(doc *fpdf.Fpdf, r *resume.Resume) {
	b := r.Basics
	doc.SetFont("Helvetica", "B", namePt)
	setColor(doc, grayDark)
	doc.CellFormat(contentWidth(), 21, translator(b.Name), "", 1, "L", false, 0, "")

	// Label directly under the name, then the contact block: every way to reach
	// him, in the body flow — never in a page header.
	if label := strings.TrimSpace(b.Label); label != "" {
		doc.SetFont("Helvetica", "", contactPt+1)
		setColor(doc, grayMid)
		doc.MultiCell(contentWidth(), 12, translator(label), "", "L", false)
	}

	var contact []string
	if loc := locationLine(b.Location); loc != "" {
		contact = append(contact, loc)
	}
	for _, v := range []string{b.Phone, b.Email, b.URL} {
		if v != "" {
			contact = append(contact, v)
		}
	}
	for _, p := range b.Profiles {
		if p.URL != "" {
			contact = append(contact, p.URL)
		}
	}

	doc.SetFont("Helvetica", "", contactPt)
	doc.MultiCell(contentWidth(), 11, translator(strings.Join(contact, "  |  ")), "", "L", false)
	bodyStyle(doc)
}

func locationLine(l resume.Location) string {
	s := l.City
	if l.Region != "" {
		if s != "" {
			s += ", "
		}
		s += l.Region
	}
	return s
}

func renderWork(doc *fpdf.Fpdf, w *resume.Work) {
	// One line per job, in the order a parser expects to find it.
	text(doc, jobLine(w))
	for _, h := range w.Highlights {
		bullet(doc, h)
	}
	space(doc, jobGap)
}

// jobLine reads "Staff Engineer, New Products Team, Mozilla Corporation, Remote (2023 - Present)".
func jobLine(w *resume.Work) string {
	var parts []string
	for _, v := range []string{w.Position, w.Name, w.Location} {
		if v != "" {
			parts = append(parts, v)
		}
	}
	line := strings.Join(parts, ", ")
	if span := dateSpan(w.StartDate, w.EndDate); span != "" {
		line += " (" + span + ")"
	}
	return line
}

func renderEducation(doc *fpdf.Fpdf, e *resume.Education) {
	var parts []string
	if e.Institution != "" {
		parts = append(parts, e.Institution)
	}
	if degree := strings.TrimSpace(e.StudyType + " " + e.Area); degree != "" {
		parts = append(parts, degree)
	}
	if e.Location != "" {
		parts = append(parts, e.Location)
	}
	line := strings.Join(parts, ", ")
	if span := dateSpan(e.StartDate, e.EndDate); span != "" {
		line += " (" + span + ")"
	}
	if e.Score != "" {
		line += ", " + e.Score
	}
	text(doc, line)
	space(doc, jobGap)
}

func publicationLine(p *resume.Publication) string {
	// "Hacking RSS and Atom - Author, Wiley, 2005 (ISBN 978-0764597589)"
	line := p.Name
	var rest []string
	if role, isbn := splitRoleAndISBN(p.Summary); role != "" {
		rest = append(rest, role)
		_ = isbn
	}
	if p.Publisher != "" {
		rest = append(rest, p.Publisher)
	}
	if p.ReleaseDate != "" {
		rest = append(rest, formatDate(p.ReleaseDate))
	}
	if len(rest) > 0 {
		line += " - " + strings.Join(rest, ", ")
	}
	if isbn := isbnOf(p.Summary); isbn != "" {
		line += " (ISBN " + isbn + ")"
	}
	return line
}

// splitRoleAndISBN pulls the "Co-author. ISBN 978-..." summary apart so the
// publisher and date can slot in between them.
func splitRoleAndISBN(summary string) (role, isbn string) {
	s := strings.TrimSpace(summary)
	if i := strings.Index(s, " ISBN "); i >= 0 {
		role = strings.TrimSuffix(strings.TrimSpace(s[:i]), ".")
		isbn = strings.TrimSpace(s[i+6:])
		return role, isbn
	}
	return strings.TrimSuffix(s, "."), ""
}

func isbnOf(summary string) string {
	_, isbn := splitRoleAndISBN(summary)
	return strings.TrimSuffix(isbn, ".")
}

// formatDate formats an ISO date (e.g. "2023-01" or "2023") as "Jan 2023" or "2023".
func formatDate(iso string) string {
	iso = strings.TrimSpace(iso)
	if iso == "" {
		return ""
	}
	if t, err := time.Parse("2006-01", iso); err == nil {
		return t.Format("Jan 2006")
	}
	if t, err := time.Parse("2006-01-02", iso); err == nil {
		return t.Format("Jan 2006")
	}
	if i := strings.IndexByte(iso, '-'); i > 0 {
		return iso[:i]
	}
	return iso
}

// dateSpan renders "Jan 2019 - Jan 2023" or "Jan 2023 - Present".
func dateSpan(start, end string) string {
	if start == "" {
		return ""
	}
	s := formatDate(start)
	if end == "" {
		return s + " - Present"
	}
	return s + " - " + formatDate(end)
}
