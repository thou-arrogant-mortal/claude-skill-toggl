# `toggl` CLI reference

Every command prints **JSON to stdout** on success. On failure it prints
`error: ...` to **stderr** and exits non-zero. The error message includes the
HTTP method, URL, status code, and Toggl's raw response body, so failures are
self-explanatory.

Global behaviour:

- **Auth**: `TOGGL_API_KEY` env var (required).
- **Workspace**: `--workspace <id>` flag > `TOGGL_WORKSPACE_ID` env > your default workspace.
- **Names vs IDs**: `--project`, `--client`, `--tags` accept names (case-insensitive) or numeric IDs.
- **Time formats**: RFC3339 or `"YYYY-MM-DD HH:MM"` (interpreted in local time, sent as UTC).
- **Date formats**: `YYYY-MM-DD`.
- **Durations**: Go-style `1h30m`, `45m`, `90s`, or a bare integer of seconds.
- **Setting a flag to empty** (e.g. `--client ""` on `project update`, `--tags ""` on
  `entry update`) explicitly clears/detaches that field. Flags you omit are left unchanged.

---

## whoami

```bash
toggl whoami
```
Returns `{ "me": {...}, "workspaces": [...] }`. Use it to discover your
`default_workspace_id` and available workspace IDs.

## client

```bash
toggl client list [--status active|archived]
toggl client create --name NAME [--notes TEXT]
toggl client update --id ID [--name NAME] [--notes TEXT]
toggl client delete --id ID
```

## project

```bash
toggl project list [--client NAME|ID] [--active]
toggl project create --name NAME [--client NAME|ID] [--billable] [--rate FLOAT]
                     [--currency CODE] [--color #RRGGBB] [--private=BOOL] [--active=BOOL]
toggl project update --id ID [--name NAME] [--client NAME|ID|""] [--billable]
                     [--active=BOOL] [--rate FLOAT] [--color #RRGGBB]
toggl project delete --id ID
```
Notes:
- `create` defaults to `--active=true` (the raw API would otherwise create it inactive).
- `--active=false` archives a project; `delete` removes it permanently.
- `--client ""` on update detaches the project from its client.

## task

Tasks require a **premium** workspace (free plans return HTTP 402).

```bash
toggl task list   --project NAME|ID
toggl task create --project NAME|ID --name NAME [--estimate 8h] [--user-id ID]
toggl task update --project NAME|ID --id ID [--name NAME] [--active=BOOL]
toggl task delete --project NAME|ID --id ID
```

## tag

```bash
toggl tag list
toggl tag create --name NAME
toggl tag update --id ID --name NEWNAME
toggl tag delete --id ID
```

## entry

```bash
toggl entry list    [--start DATE] [--end DATE]
toggl entry current
toggl entry start   --description TEXT [--project P] [--tags a,b] [--billable]
                    [--create-tags] [--start TIME]
toggl entry stop    [--id ID]
toggl entry create  --description TEXT --start TIME (--stop TIME | --duration DUR)
                    [--project P] [--task TASK_ID] [--tags a,b] [--create-tags] [--billable]
toggl entry update  --id ID [--description TEXT] [--start TIME] [--stop TIME]
                    [--duration DUR] [--project P|""] [--tags a,b|""] [--billable]
toggl entry delete  --id ID
```
Notes:
- `start` creates a **running** timer (duration `-1`). `stop` with no `--id` stops
  the currently running timer.
- `create` needs `--start` plus either `--stop` or `--duration`.
- `--tags` replaces the entry's full tag set. Unknown tag names error unless you
  pass `--create-tags`, which creates them on the fly.
- `--project ""` / `--tags ""` on update clear those fields.
- `--task` takes a numeric task ID (resolve names via `toggl task list` first).

## report

```bash
toggl report summary  --start DATE --end DATE [--project ...] [--client ...] [--tags ...] [--billable]
toggl report detailed --start DATE --end DATE [same filters]
toggl report pdf      --start DATE --end DATE [same filters] --out FILE.pdf
```
- `summary` → totals per project: `{ total_seconds, total_hours, projects: [...] }`.
- `detailed` → one object per entry with `hours`, `billable`, `start`, `stop`;
  follows Toggl's pagination automatically to return **all** rows.
- `pdf` → Toggl's own native detailed-report PDF (for an invoice-styled PDF use
  `toggl invoice` instead).
- Filters accept comma-separated lists, e.g. `--project "Acme,Beta"`.
- Defaults: `--start` = first day of the current month, `--end` = today.

## invoice

```bash
toggl invoice --start DATE --end DATE --rate FLOAT [report filters]
              [--currency CODE] [--tax PERCENT] [--number STR]
              [--from STR] [--to STR] [--issue-date DATE] [--due-date DATE]
              [--notes STR] [--group entry|project|day|description]
              [--config FILE.json] --out FILE.pdf
```
Renders an invoice-ready PDF from the time entries in the range. `--rate` (or a
`rate` in the config file) is **required**. Use `\n` inside `--from`, `--to`,
and `--notes` for line breaks. Returns a JSON summary with subtotal, tax, and
total. Full guide: [INVOICING.md](INVOICING.md).

---

## Scripting tips

- Pipe to `jq` (or `python3 -c`) to extract fields:
  ```bash
  toggl report summary --start 2026-06-01 --end 2026-06-30 | jq '.total_hours'
  ID=$(toggl project create --name New | jq -r '.id')
  ```
- Exit code is `0` on success, `1` on any error — safe for `set -e` scripts.
- For bulk logging, loop over `entry create` calls; each is an independent API write.
