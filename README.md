# toggl-time-tracking — a Claude skill for Toggl Track

A self-contained [Claude](https://claude.com/claude-code) **skill** that lets a
Claude agent (or you, from a shell) drive [Toggl Track](https://toggl.com)
end-to-end: manage clients, projects, tasks, tags and time entries, pull
reports, and generate **invoice-ready PDFs** from billed hours.

The heavy lifting is a small, dependency-light **Go 1.26** CLI (`toggl`). Claude
reads [`SKILL.md`](SKILL.md) to learn the commands; everything prints JSON so
results are easy to parse.

## What it can do

- **Clients / Projects / Tasks / Tags** — full create / list / update / delete.
- **Time entries** — start & stop live timers, log past work, edit, delete; refer
  to projects and tags by **name or ID**.
- **Reports** — summary (per project) and detailed (per entry, auto-paginated),
  plus Toggl's native PDF export.
- **Invoices** — render clean, professional PDFs (line items, hours, rate, VAT,
  totals, seller/buyer blocks, notes) straight from tracked hours, ready to drop
  into invoicing. Group by entry, project, day, or description.

## Quick start

```bash
# 1. Install into your Claude skills directory
git clone git@github.com:thou-arrogant-mortal/claude-skill-toggl.git \
  ~/.claude/skills/toggl-time-tracking
cd ~/.claude/skills/toggl-time-tracking

# 2. Add your Toggl API token to your Claude settings.json "env" block:
#      "env": { "TOGGL_API_KEY": "<token from https://track.toggl.com/profile>" }
#    (or `export TOGGL_API_KEY=...` for shell use)

# 3. Build the CLI (Go 1.26+, pure Go, no system deps)
go build -o bin/toggl ./cmd/toggl

# 4. Verify
./bin/toggl whoami
```

Then just ask Claude things like *"log 3 hours on Acme today"*, *"how much did I
bill in May?"*, or *"make an invoice for Acme for last month at 120 €/h"*.

See [docs/INSTALL.md](docs/INSTALL.md) for detailed setup and
[docs/CLI.md](docs/CLI.md) for the full command reference.

## Security

This is a **public repo**. It contains **no credentials** — the CLI reads the
Toggl token from the `TOGGL_API_KEY` environment variable at runtime. The
`.gitignore` excludes the built binary, generated PDFs, and any local
`*.secret`/`invoice*.json` config so you don't accidentally commit anything
sensitive. Never paste your token into tracked files.

## Layout

```
SKILL.md              Instructions Claude loads to use the skill
cmd/toggl/            CLI entrypoint and command handlers
internal/toggl/       Toggl API v9 + Reports v3 client
internal/invoice/     Invoice PDF rendering (pure Go, go-pdf/fpdf)
docs/                 INSTALL, CLI reference, INVOICING guide
examples/             Sample invoice config
```

## License

MIT — see [LICENSE](LICENSE).
