---
name: toggl-time-tracking
description: >-
  Manage Toggl Track time tracking from the command line: create and edit
  clients, projects, tasks, tags and time entries (start/stop timers or log past
  work), pull summary/detailed reports, and render invoice-ready PDFs from billed
  hours. Use whenever the user mentions Toggl, time tracking, timesheets, logging
  hours, "how much did I work", or generating an invoice/report from tracked time.
---

# Toggl Time Tracking

A Go-powered CLI (`toggl`) that wraps the Toggl Track API v9 and Reports API v3.
Everything is exposed as subcommands that print **JSON to stdout**, so you can
parse results directly. It can create/modify/delete clients, projects, tasks,
tags and time entries, run reports, and generate polished **invoice PDFs**.

## Setup (do this once)

1. **Credentials** — the CLI reads `TOGGL_API_KEY` from the environment. The user
   keeps it in the `env` block of their Claude `settings.json`:
   ```json
   "env": { "TOGGL_API_KEY": "<toggl api token>" }
   ```
   Optional: `TOGGL_WORKSPACE_ID` to pin a non-default workspace.
   The token is at https://track.toggl.com/profile (bottom of the page).
   **Never print, commit, or echo this token.**

2. **Build the binary** if `bin/toggl` does not exist in this skill's directory:
   ```bash
   cd "<this skill dir>" && go build -o bin/toggl ./cmd/toggl
   ```
   Requires Go 1.26+. The build is pure Go (no cgo, no system deps).

3. **Sanity check**: `bin/toggl whoami` should print the user and their workspaces.

Throughout this doc, `toggl` means `<skill dir>/bin/toggl`. Use the absolute path
when running it.

## Core concepts

- **Output is JSON.** Parse it; don't screen-scrape. Errors go to stderr and the
  process exits non-zero, with the HTTP status and Toggl's response body included.
- **Names or IDs.** `--project`, `--client`, and `--tags` accept either a numeric
  ID or a name (case-insensitive). Ambiguous names error out — fall back to IDs.
- **Workspace** defaults to the user's default workspace. Override per command
  with `--workspace <id>` or globally with `$TOGGL_WORKSPACE_ID`.
- **Times**: RFC3339 (`2026-06-02T09:00:00+03:00`) or local `"YYYY-MM-DD HH:MM"`.
  **Dates**: `YYYY-MM-DD`. **Durations**: `1h30m`, `45m`, or plain seconds.
- **Confirm destructive actions.** `delete` is permanent. Confirm with the user
  before deleting entries, projects, or clients unless they clearly asked.

## Command reference

```
toggl whoami                       # user + workspaces

toggl client  list [--status active|archived]
toggl client  create  --name NAME [--notes ...]
toggl client  update  --id N [--name ...] [--notes ...]
toggl client  delete  --id N

toggl project list   [--client NAME|ID] [--active]
toggl project create --name NAME [--client NAME|ID] [--billable] [--rate N]
                                  [--currency EUR] [--color #RRGGBB] [--active=false]
toggl project update --id N [--name ...] [--client NAME|ID|""] [--billable]
                            [--active=false] [--rate N]
toggl project delete --id N

toggl task list   --project NAME|ID                      # premium workspaces only
toggl task create --project NAME|ID --name NAME [--estimate 8h] [--user-id N]
toggl task update --project NAME|ID --id N [--name ...] [--active=false]
toggl task delete --project NAME|ID --id N

toggl tag list
toggl tag create --name NAME
toggl tag update --id N --name NEWNAME
toggl tag delete --id N

toggl entry list    [--start YYYY-MM-DD] [--end YYYY-MM-DD]
toggl entry current                                      # the running timer, if any
toggl entry start   --description "..." [--project P] [--tags a,b] [--billable]
                                        [--create-tags] [--start "YYYY-MM-DD HH:MM"]
toggl entry stop    [--id N]                             # default: stop running timer
toggl entry create  --description "..." --start "YYYY-MM-DD HH:MM"
                    (--stop "YYYY-MM-DD HH:MM" | --duration 2h30m)
                    [--project P] [--task T] [--tags a,b] [--create-tags] [--billable]
toggl entry update  --id N [--description ...] [--start ...] [--stop ...]
                          [--duration ...] [--project P|""] [--tags a,b|""] [--billable]
toggl entry delete  --id N

toggl report summary  --start DATE --end DATE [--project ...] [--client ...]
                                              [--tags ...] [--billable]
toggl report detailed --start DATE --end DATE [filters...]   # per-entry, paginated
toggl report pdf      --start DATE --end DATE [filters...] --out report.pdf  # Toggl's native PDF

toggl invoice --start DATE --end DATE --rate N [filters...]
              [--currency EUR] [--tax 25.5] [--number INV-001]
              [--from "Seller\nLine2"] [--to "Buyer\nLine2"]
              [--issue-date DATE] [--due-date DATE] [--notes "..."]
              [--group entry|project|day|description]
              [--config invoice.json] --out invoice.pdf
```

`--project`/`--client`/`--tags` on report and invoice commands accept
comma-separated lists. Defaults: `--start` = first of this month, `--end` = today.

## Common workflows

**Log past work** (most common): create a completed entry.
```bash
toggl entry create --description "Reviewed PRs and fixed CI" \
  --project "Textback.ai" --start "2026-06-02 09:00" --duration 3h --billable
```

**Live timer**: `toggl entry start --description "..." --project X`, later `toggl entry stop`.

**Weekly hours**: `toggl report summary --start 2026-06-01 --end 2026-06-07`.

**Invoice from billed hours** → see [docs/INVOICING.md](docs/INVOICING.md):
```bash
toggl invoice --start 2026-05-01 --end 2026-05-31 --project "Acme Corp" \
  --rate 120 --currency EUR --tax 25.5 --number "INV-2026-014" \
  --from "TrustBNK Oy\nHelsinki, Finland\nVAT FI12345678" \
  --to "Acme Corp\n123 Market St" \
  --notes "Net 14 days. IBAN: FI00 0000 0000 0000 00" \
  --group day --out ~/invoices/INV-2026-014.pdf
```

## More docs

- [docs/INSTALL.md](docs/INSTALL.md) — install into any Claude setup, credentials, troubleshooting.
- [docs/CLI.md](docs/CLI.md) — every flag, exit codes, JSON shapes, scripting tips.
- [docs/INVOICING.md](docs/INVOICING.md) — invoice config file, grouping, per-project rates, tax.

## Guardrails

- Treat `TOGGL_API_KEY` as a secret: never echo it, log it, or write it to files
  the user might commit.
- Verify dates before bulk operations; Toggl times are stored in UTC but the CLI
  accepts local input and converts.
- `delete` and `--active=false` (archive) are not auto-confirmed by Toggl — ask first.
