// Package invoice turns Toggl detailed-report rows into an invoice-ready PDF.
//
// The layout is a clean, professional time-sheet invoice: a header with
// seller/buyer blocks and invoice metadata, a line-item table (description,
// hours, rate, amount), and a totals block with optional tax. It is rendered
// with the pure-Go go-pdf/fpdf library, so no system fonts or external
// binaries are required.
package invoice

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/thou-arrogant-mortal/claude-skill-toggl/internal/toggl"
)

// Grouping controls how detailed rows collapse into invoice line items.
type Grouping string

const (
	GroupEntry       Grouping = "entry"       // one line per report row (default)
	GroupProject     Grouping = "project"     // one line per project
	GroupDay         Grouping = "day"         // one line per calendar day
	GroupDescription Grouping = "description" // one line per distinct description
)

// LineItem is a single billable row on the invoice.
type LineItem struct {
	Description string
	Seconds     int64
	Rate        float64 // hourly rate applied to this line
}

// Hours returns the decimal hours for the line.
func (li LineItem) Hours() float64 { return float64(li.Seconds) / 3600.0 }

// Amount returns Hours * Rate.
func (li LineItem) Amount() float64 { return li.Hours() * li.Rate }

// Invoice is the data needed to render a PDF.
type Invoice struct {
	Number      string
	IssueDate   string // YYYY-MM-DD; defaults to today if empty
	DueDate     string // YYYY-MM-DD; optional
	From        string // seller block, newline-separated
	To          string // buyer block, newline-separated
	Currency    string // e.g. "EUR", "USD"
	PeriodStart string
	PeriodEnd   string
	Notes       string
	TaxPercent  float64 // e.g. 25.5 for Finnish VAT; 0 = no tax line
	Items       []LineItem
}

// BuildOptions configures how report rows become line items.
type BuildOptions struct {
	Grouping     Grouping
	DefaultRate  float64
	RatesByName  map[string]float64 // project-name -> rate override
	ProjectNames map[int64]string   // project-id -> name (for labelling/rates)
}

// BuildItems collapses detailed report rows into invoice line items.
func BuildItems(rows []toggl.DetailedRow, opts BuildOptions) []LineItem {
	if opts.Grouping == "" {
		opts.Grouping = GroupEntry
	}
	projName := func(id *int64) string {
		if id == nil {
			return "(no project)"
		}
		if n, ok := opts.ProjectNames[*id]; ok {
			return n
		}
		return fmt.Sprintf("project %d", *id)
	}
	rateFor := func(id *int64) float64 {
		if id != nil {
			if r, ok := opts.RatesByName[opts.ProjectNames[*id]]; ok {
				return r
			}
		}
		return opts.DefaultRate
	}

	// Aggregate into an ordered map keyed by the grouping dimension.
	type agg struct {
		desc    string
		seconds int64
		rate    float64
		order   int
	}
	buckets := map[string]*agg{}
	var order int
	add := func(key, desc string, seconds int64, rate float64) {
		if b, ok := buckets[key]; ok {
			b.seconds += seconds
			return
		}
		buckets[key] = &agg{desc: desc, seconds: seconds, rate: rate, order: order}
		order++
	}

	for _, r := range rows {
		secs := r.Seconds()
		switch opts.Grouping {
		case GroupProject:
			name := projName(r.ProjectID)
			add(name, name, secs, rateFor(r.ProjectID))
		case GroupDescription:
			d := r.Description
			if d == "" {
				d = "(no description)"
			}
			add(d, d, secs, rateFor(r.ProjectID))
		case GroupDay:
			for _, e := range r.TimeEntries {
				day := e.Start
				if len(day) >= 10 {
					day = day[:10]
				}
				add(day, day, e.Seconds, rateFor(r.ProjectID))
			}
		default: // GroupEntry
			d := r.Description
			if d == "" {
				d = "(no description)"
			}
			label := d
			if name := projName(r.ProjectID); name != "" && name != "(no project)" {
				label = name + " — " + d
			}
			// unique key per row so entries are not merged
			add(fmt.Sprintf("%d", r.RowNumber), label, secs, rateFor(r.ProjectID))
		}
	}

	items := make([]LineItem, 0, len(buckets))
	keys := make([]string, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return buckets[keys[i]].order < buckets[keys[j]].order })
	for _, k := range keys {
		b := buckets[k]
		items = append(items, LineItem{Description: b.desc, Seconds: b.seconds, Rate: b.rate})
	}
	return items
}

// Totals returns subtotal, tax, and grand total.
func (inv Invoice) Totals() (subtotal, tax, total float64) {
	for _, li := range inv.Items {
		subtotal += li.Amount()
	}
	tax = subtotal * inv.TaxPercent / 100.0
	total = subtotal + tax
	return
}

// TotalSeconds sums billed time across all line items.
func (inv Invoice) TotalSeconds() int64 {
	var s int64
	for _, li := range inv.Items {
		s += li.Seconds
	}
	return s
}

// Render writes the invoice PDF to path.
func (inv Invoice) Render(path string) error {
	if inv.IssueDate == "" {
		inv.IssueDate = time.Now().Format("2006-01-02")
	}
	cur := inv.Currency
	if cur == "" {
		cur = "EUR"
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("") // map UTF-8 -> cp1252 (covers Nordic chars)
	pdf.SetMargins(18, 18, 18)
	pdf.SetAutoPageBreak(true, 18)
	pdf.AddPage()

	const (
		ink  = 0x22
		mute = 0x77
		line = 0xDD
	)
	dark := func() { pdf.SetTextColor(ink, ink, ink) }
	muted := func() { pdf.SetTextColor(mute, mute, mute) }

	// ---- Title ----
	pdf.SetFont("Helvetica", "B", 26)
	dark()
	pdf.CellFormat(0, 12, "INVOICE", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	muted()
	if inv.Number != "" {
		pdf.CellFormat(0, 6, tr("No. "+inv.Number), "", 1, "L", false, 0, "")
	}
	pdf.Ln(2)

	// ---- Meta (right aligned) + parties ----
	leftX := pdf.GetX()
	topY := pdf.GetY()

	// From / To blocks (left column)
	pdf.SetFont("Helvetica", "B", 9)
	muted()
	pdf.CellFormat(90, 5, "FROM", "", 2, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	dark()
	writeBlock(pdf, tr, inv.From, 90)
	pdf.Ln(2)
	pdf.SetFont("Helvetica", "B", 9)
	muted()
	pdf.CellFormat(90, 5, "BILL TO", "", 2, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	dark()
	writeBlock(pdf, tr, inv.To, 90)
	leftEndY := pdf.GetY()

	// Meta block (right column)
	pdf.SetXY(leftX+110, topY)
	metaRow := func(label, val string) {
		if val == "" {
			return
		}
		pdf.SetX(leftX + 110)
		pdf.SetFont("Helvetica", "B", 9)
		muted()
		pdf.CellFormat(35, 6, label, "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 10)
		dark()
		pdf.CellFormat(45, 6, tr(val), "", 1, "R", false, 0, "")
	}
	metaRow("Issue date", inv.IssueDate)
	metaRow("Due date", inv.DueDate)
	period := ""
	if inv.PeriodStart != "" || inv.PeriodEnd != "" {
		period = inv.PeriodStart + " – " + inv.PeriodEnd
	}
	metaRow("Period", period)
	metaRow("Currency", cur)

	if leftEndY > pdf.GetY() {
		pdf.SetY(leftEndY)
	}
	pdf.Ln(6)

	// ---- Line item table ----
	const (
		wDesc = 104.0
		wHrs  = 22.0
		wRate = 24.0
		wAmt  = 24.0
	)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetFillColor(0x2A, 0x2A, 0x2A)
	pdf.SetTextColor(0xFF, 0xFF, 0xFF)
	pdf.CellFormat(wDesc, 8, "DESCRIPTION", "", 0, "L", true, 0, "")
	pdf.CellFormat(wHrs, 8, "HOURS", "", 0, "R", true, 0, "")
	pdf.CellFormat(wRate, 8, "RATE", "", 0, "R", true, 0, "")
	pdf.CellFormat(wAmt, 8, "AMOUNT", "", 1, "R", true, 0, "")

	pdf.SetFont("Helvetica", "", 9)
	pdf.SetDrawColor(line, line, line)
	fill := false
	for _, li := range inv.Items {
		x, y := pdf.GetX(), pdf.GetY()
		// Measure wrapped description height.
		lines := pdf.SplitLines([]byte(tr(li.Description)), wDesc-2)
		rowH := float64(len(lines)) * 5
		if rowH < 7 {
			rowH = 7
		}
		if fill {
			pdf.SetFillColor(0xF6, 0xF6, 0xF6)
		} else {
			pdf.SetFillColor(0xFF, 0xFF, 0xFF)
		}
		dark()
		pdf.Rect(x, y, wDesc+wHrs+wRate+wAmt, rowH, "F")
		pdf.MultiCell(wDesc, 5, tr(li.Description), "", "L", false)
		pdf.SetXY(x+wDesc, y)
		pdf.CellFormat(wHrs, rowH, fmt.Sprintf("%.2f", li.Hours()), "", 0, "R", false, 0, "")
		pdf.CellFormat(wRate, rowH, fmt.Sprintf("%.2f", li.Rate), "", 0, "R", false, 0, "")
		pdf.CellFormat(wAmt, rowH, money(li.Amount()), "", 1, "R", false, 0, "")
		pdf.SetXY(x, y+rowH)
		fill = !fill
	}

	// Top border of totals
	pdf.Ln(2)
	subtotal, tax, total := inv.Totals()
	totalsRow := func(label, val string, bold bool) {
		pdf.SetX(18 + wDesc)
		style := ""
		if bold {
			style = "B"
		}
		pdf.SetFont("Helvetica", style, 10)
		dark()
		pdf.CellFormat(wHrs+wRate, 7, label, "", 0, "R", false, 0, "")
		pdf.CellFormat(wAmt, 7, tr(val), "", 1, "R", false, 0, "")
	}
	totalsRow("Subtotal", money(subtotal)+" "+cur, false)
	if inv.TaxPercent > 0 {
		totalsRow(fmt.Sprintf("VAT %.1f%%", inv.TaxPercent), money(tax)+" "+cur, false)
	}
	pdf.SetDrawColor(ink, ink, ink)
	pdf.SetX(18 + wDesc)
	pdf.CellFormat(wHrs+wRate+wAmt, 1, "", "T", 1, "", false, 0, "")
	totalsRow("TOTAL", money(total)+" "+cur, true)

	// Hours summary
	pdf.Ln(2)
	muted()
	pdf.SetFont("Helvetica", "", 9)
	pdf.CellFormat(0, 6, tr(fmt.Sprintf("Total billed time: %s (%.2f h)",
		formatDuration(inv.TotalSeconds()), float64(inv.TotalSeconds())/3600.0)), "", 1, "L", false, 0, "")

	// ---- Notes ----
	if strings.TrimSpace(inv.Notes) != "" {
		pdf.Ln(6)
		pdf.SetFont("Helvetica", "B", 9)
		muted()
		pdf.CellFormat(0, 5, "NOTES", "", 1, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 9)
		dark()
		pdf.MultiCell(0, 5, tr(inv.Notes), "", "L", false)
	}

	// ---- Footer ----
	pdf.SetY(-15)
	pdf.SetFont("Helvetica", "I", 8)
	muted()
	pdf.CellFormat(0, 6, tr("Generated from Toggl Track time entries · claude-skill-toggl"), "", 0, "C", false, 0, "")

	return pdf.OutputFileAndClose(path)
}

func writeBlock(pdf *fpdf.Fpdf, tr func(string) string, block string, w float64) {
	block = strings.TrimSpace(block)
	if block == "" {
		pdf.CellFormat(w, 5, "—", "", 2, "L", false, 0, "")
		return
	}
	for _, l := range strings.Split(block, "\n") {
		pdf.CellFormat(w, 5, tr(l), "", 2, "L", false, 0, "")
	}
}

func money(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

func formatDuration(seconds int64) string {
	h := seconds / 3600
	m := (seconds % 3600) / 60
	return fmt.Sprintf("%dh %02dm", h, m)
}
