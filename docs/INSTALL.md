# Installing the Toggl skill into a Claude setup

This skill is a normal Claude skill directory plus a Go CLI you build once. It
works in Claude Code (and any Claude that loads file-based skills).

## 1. Get the files into the skills directory

Claude looks for skills under `~/.claude/skills/<name>/`. Clone there:

```bash
git clone git@github.com:thou-arrogant-mortal/claude-skill-toggl.git \
  ~/.claude/skills/toggl-time-tracking
```

(HTTPS works too: `https://github.com/thou-arrogant-mortal/claude-skill-toggl.git`.)

For a project-scoped install instead, clone into `<repo>/.claude/skills/toggl-time-tracking`.

## 2. Provide the Toggl API token

The CLI authenticates with HTTP Basic auth using your **API token** as the
username and the literal string `api_token` as the password (this is how Toggl's
API works). You only need to supply the token via an environment variable.

Find your token at <https://track.toggl.com/profile> → *API Token* (page bottom).

**Recommended (Claude Code):** add it to the `env` block of your `settings.json`
(`~/.claude/settings.json` for user scope). This is exactly where this repo's
author keeps it, and it never touches the repo:

```json
{
  "env": {
    "TOGGL_API_KEY": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
  }
}
```

Optional extra key to pin a workspace (otherwise your default workspace is used):

```json
"TOGGL_WORKSPACE_ID": "21271105"
```

**Shell use:** `export TOGGL_API_KEY=...` in your profile.

> Security: this is a public repo. The token is a secret — keep it in
> `settings.json`/your shell env only. Never commit it, echo it, or write it
> into any tracked file. The `.gitignore` here is set up to avoid accidental
> leaks, but the env-var approach means the secret never enters the repo at all.

## 3. Build the CLI

Requires **Go 1.26+**. The build is pure Go (no cgo, no system libraries).

```bash
cd ~/.claude/skills/toggl-time-tracking
go build -o bin/toggl ./cmd/toggl
```

This produces `bin/toggl`. The skill instructions tell Claude to run this build
automatically if the binary is missing.

To install it on your `PATH` instead (optional):

```bash
go build -o "$(go env GOBIN)/toggl" ./cmd/toggl   # or any dir on PATH
```

## 4. Verify

```bash
./bin/toggl whoami
```

You should get JSON with your name, email, and workspaces. If you see
`TOGGL_API_KEY is not set`, the env var isn't reaching the process — re-check
step 2 and restart your shell / Claude session so the new env is picked up.

## Updating

```bash
cd ~/.claude/skills/toggl-time-tracking
git pull
go build -o bin/toggl ./cmd/toggl
```

## Troubleshooting

| Symptom | Cause / fix |
|---|---|
| `TOGGL_API_KEY is not set` | Env var not exported / not in `settings.json env`; restart session. |
| `HTTP 401` / `403` | Token wrong or revoked. Regenerate at track.toggl.com/profile. |
| `HTTP 402` on `task ...` | Tasks are a Toggl **premium** feature; the workspace is on a free plan. |
| `project name ... is ambiguous` | Two projects share the name — pass the numeric ID. |
| `no project named ...` | Name typo or wrong workspace; run `toggl project list`. |
| `go: command not found` | Install Go 1.26+ from <https://go.dev/dl/>. |
| Wrong workspace | Set `--workspace <id>` or `TOGGL_WORKSPACE_ID`; list via `toggl whoami`. |

## Uninstall

```bash
rm -rf ~/.claude/skills/toggl-time-tracking
```

and remove `TOGGL_API_KEY` from your `settings.json` / shell profile.
