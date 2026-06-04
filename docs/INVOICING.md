# Generating invoices from tracked time

`toggl invoice` turns the time entries in a date range into a clean, A4 PDF you
can attach to (or use as) a client invoice. It pulls the **detailed report** for
the period, collapses entries into line items, applies your hourly rate(s) and
tax, and renders the PDF with a pure-Go engine (no LibreOffice, no system fonts).

## The layout

- Header: `INVOICE`, invoice number, **FROM** (seller) and **BILL TO** (buyer)
  blocks, plus issue date, due date, billing period, and currency.
- Table: one row per line item — **Description · Hours · Rate · Amount**.
- Totals: subtotal, optional VAT/tax line, and grand **TOTAL**.
- A "total billed time" summary and a free-form **NOTES** block (payment terms,
  IBAN, etc.).

Nordic and other Latin-1 characters (ä, ö, å, é, …) render correctly.

## Minimal example

```bash
toggl invoice \
  --start 2026-05-01 --end 2026-05-31 \
  --project "Acme Corp" \
  --rate 120 --currency EUR \
  --out invoice.pdf
```

## Full example

```bash
toggl invoice \
  --start 2026-05-01 --end 2026-05-31 \
  --client "Acme Corp" \
  --rate 120 --currency EUR --tax 25.5 \
  --number "INV-2026-014" \
  --issue-date 2026-06-01 --due-date 2026-06-15 \
  --from "TrustBNK Oy\nMannerheimintie 1\n00100 Helsinki\nVAT FI12345678" \
  --to   "Acme Corp\n123 Market Street\nSan Francisco, CA" \
  --notes "Payment terms: Net 14 days.\nIBAN: FI00 0000 0000 0000 00\nBIC: NDEAFIHH" \
  --group day \
  --out ~/invoices/INV-2026-014.pdf
```

`\n` becomes a line break in `--from`, `--to`, and `--notes`.

## Grouping (`--group`)

How time entries collapse into line items:

| `--group`     | One line per…                | Good for |
|---------------|------------------------------|----------|
| `entry` (default) | report row (`Project — description`) | itemised, transparent invoices |
| `project`     | project                      | retainer / fixed-scope billing |
| `day`         | calendar day                 | daily-rate or daily-summary billing |
| `description` | distinct description text    | recurring task types |

## Filtering what's billed

The same filters as reports apply, so you invoice exactly the right work:

- `--project "Acme,Beta"` — only these projects (names or IDs, comma-separated).
- `--client "Acme Corp"` — every project under a client.
- `--tags "billable,onsite"` — only entries with these tags.
- `--billable` — only entries flagged billable in Toggl.

Combine with the date range. If nothing matches, the command errors instead of
producing an empty invoice.

## Config file (`--config`)

For repeat clients, keep the boilerplate in a JSON file and override per run on
the command line (flags win over the file). See
[`examples/invoice.json`](../examples/invoice.json):

```json
{
  "number": "INV-2026-014",
  "from": "TrustBNK Oy\nMannerheimintie 1\n00100 Helsinki\nVAT FI12345678",
  "to": "Acme Corp\n123 Market Street\nSan Francisco, CA",
  "currency": "EUR",
  "rate": 120,
  "tax_percent": 25.5,
  "group": "day",
  "notes": "Payment terms: Net 14 days.\nIBAN: FI00 0000 0000 0000 00",
  "rates": {
    "Acme Corp - Backend": 130,
    "Acme Corp - Advisory": 180
  }
}
```

```bash
toggl invoice --config examples/invoice.json \
  --start 2026-05-01 --end 2026-05-31 --client "Acme Corp" \
  --number "INV-2026-015" --out invoice.pdf
```

In a config JSON, use real newlines or `\n` escapes inside string values (both work).

### Per-project rates

`"rates"` maps a **project name** to an hourly rate, overriding the default
`rate`/`--rate` for line items belonging to that project. Any project not listed
uses the default rate. (Per-project rates apply when grouping by `entry`,
`project`, or `description`; `day` grouping mixes projects, so it uses the
default rate.)

## Output

The command writes the PDF and prints a JSON summary:

```json
{
  "file": "invoice.pdf", "line_items": 12,
  "total_seconds": 158400, "total_hours": 44.0,
  "subtotal": 5280.0, "tax": 1346.4, "total": 6626.4, "currency": "EUR"
}
```

Use these numbers to cross-check against the client's PO or your invoicing system.

## Tips

- Run `toggl report detailed --start ... --end ... --project ...` first to preview
  exactly which entries will be billed before generating the PDF.
- `--tax 0` (or omitting it) suppresses the VAT line entirely.
- Keep generated PDFs out of the repo — `.gitignore` already excludes `*.pdf`.
