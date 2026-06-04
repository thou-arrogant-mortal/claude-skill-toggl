package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/thou-arrogant-mortal/claude-skill-toggl/internal/invoice"
)

// invoiceConfig mirrors the JSON config file accepted via --config. Every field
// can also be set with a flag; flags win over the file.
type invoiceConfig struct {
	Number    string             `json:"number"`
	IssueDate string             `json:"issue_date"`
	DueDate   string             `json:"due_date"`
	From      string             `json:"from"`
	To        string             `json:"to"`
	Currency  string             `json:"currency"`
	Rate      float64            `json:"rate"`
	Tax       float64            `json:"tax_percent"`
	Notes     string             `json:"notes"`
	Group     string             `json:"group"`
	Rates     map[string]float64 `json:"rates"` // project-name -> hourly rate
}

func cmdInvoice(ctx context.Context, args []string) error {
	fs, ws := flagSet("invoice")
	rf := registerReportFlags(fs)
	configPath := fs.String("config", "", "path to a JSON invoice config (see docs/INVOICING.md)")
	out := fs.String("out", "invoice.pdf", "output PDF path")
	number := fs.String("number", "", "invoice number")
	from := fs.String("from", "", "seller block (use \\n for line breaks)")
	to := fs.String("to", "", "buyer block (use \\n for line breaks)")
	issue := fs.String("issue-date", "", "issue date YYYY-MM-DD (default: today)")
	due := fs.String("due-date", "", "due date YYYY-MM-DD")
	currency := fs.String("currency", "", "currency code, e.g. EUR")
	rate := fs.Float64("rate", 0, "default hourly rate")
	tax := fs.Float64("tax", 0, "tax/VAT percent, e.g. 25.5")
	notes := fs.String("notes", "", "free-form notes / payment details")
	group := fs.String("group", "", "line grouping: entry|project|day|description (default entry)")

	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	seen := setFlags(fs)

	// Load config file, then apply flag overrides.
	cfg := invoiceConfig{}
	if *configPath != "" {
		raw, err := os.ReadFile(*configPath)
		if err != nil {
			return fmt.Errorf("read invoice config: %w", err)
		}
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return fmt.Errorf("parse invoice config: %w", err)
		}
	}
	overrideStr(seen, "number", *number, &cfg.Number)
	overrideStr(seen, "from", unescape(*from), &cfg.From)
	overrideStr(seen, "to", unescape(*to), &cfg.To)
	overrideStr(seen, "issue-date", *issue, &cfg.IssueDate)
	overrideStr(seen, "due-date", *due, &cfg.DueDate)
	overrideStr(seen, "currency", *currency, &cfg.Currency)
	overrideStr(seen, "notes", unescape(*notes), &cfg.Notes)
	overrideStr(seen, "group", *group, &cfg.Group)
	if seen["rate"] {
		cfg.Rate = *rate
	}
	if seen["tax"] {
		cfg.Tax = *tax
	}
	if cfg.Rate <= 0 {
		return fmt.Errorf("an hourly --rate (or \"rate\" in --config) is required and must be > 0")
	}

	// Pull the time entries for the period.
	f, err := rf.build(ctx, c, wsID, seen)
	if err != nil {
		return err
	}
	rows, err := c.Detailed(ctx, wsID, f)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("no time entries found for %s..%s with the given filters", f.StartDate, f.EndDate)
	}
	names, err := projectNameMap(ctx, c, wsID)
	if err != nil {
		return err
	}

	items := invoice.BuildItems(rows, invoice.BuildOptions{
		Grouping:     invoice.Grouping(strings.TrimSpace(cfg.Group)),
		DefaultRate:  cfg.Rate,
		RatesByName:  cfg.Rates,
		ProjectNames: names,
	})

	inv := invoice.Invoice{
		Number:      cfg.Number,
		IssueDate:   cfg.IssueDate,
		DueDate:     cfg.DueDate,
		From:        cfg.From,
		To:          cfg.To,
		Currency:    cfg.Currency,
		PeriodStart: f.StartDate,
		PeriodEnd:   f.EndDate,
		Notes:       cfg.Notes,
		TaxPercent:  cfg.Tax,
		Items:       items,
	}
	if err := inv.Render(*out); err != nil {
		return err
	}
	sub, taxAmt, total := inv.Totals()
	cur := inv.Currency
	if cur == "" {
		cur = "EUR"
	}
	return printJSON(map[string]any{
		"file":          *out,
		"line_items":    len(items),
		"total_seconds": inv.TotalSeconds(),
		"total_hours":   round2(float64(inv.TotalSeconds()) / 3600),
		"subtotal":      round2(sub),
		"tax":           round2(taxAmt),
		"total":         round2(total),
		"currency":      cur,
	})
}

func overrideStr(seen map[string]bool, flagName, val string, dst *string) {
	if seen[flagName] {
		*dst = val
	}
}

// unescape turns the literal two-character sequence \n into a real newline so
// multi-line --from/--to blocks can be passed on one command line.
func unescape(s string) string {
	return strings.ReplaceAll(s, `\n`, "\n")
}
