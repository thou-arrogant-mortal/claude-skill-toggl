// Command toggl is a CLI wrapper around the Toggl Track API, built so a Claude
// agent (or a human) can manage clients, projects, tasks, tags, time entries,
// and generate invoice-ready PDF reports.
//
// Authentication comes from the TOGGL_API_KEY environment variable. See
// SKILL.md and docs/INSTALL.md for setup. All commands print JSON to stdout by
// default; errors go to stderr and set a non-zero exit code.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/thou-arrogant-mortal/claude-skill-toggl/internal/toggl"
)

const usage = `toggl — Toggl Track CLI (clients, projects, tasks, tags, time entries, reports, invoices)

USAGE
  toggl <group> <command> [flags]

GROUPS
  whoami                         Show the authenticated user and workspaces
  client   list|create|update|delete
  project  list|create|update|delete
  task     list|create|update|delete
  tag      list|create|update|delete
  entry    list|current|start|stop|create|update|delete
  report   summary|detailed|pdf
  invoice                        Render an invoice-ready PDF from time entries

Run "toggl <group> <command> -h" for command-specific flags.

ENVIRONMENT
  TOGGL_API_KEY        (required) Toggl API token
  TOGGL_WORKSPACE_ID   (optional) override the default workspace

Most commands accept names or numeric IDs for --project, --client and --tags.
All timestamps are RFC3339 or "YYYY-MM-DD HH:MM" (local time). Dates are "YYYY-MM-DD".
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error: "+err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	group := args[0]
	rest := args[1:]

	switch group {
	case "-h", "--help", "help":
		fmt.Print(usage)
		return nil
	case "whoami":
		return cmdWhoami(ctx)
	case "client":
		return dispatch(ctx, "client", rest, map[string]cmdFunc{
			"list": cmdClientList, "create": cmdClientCreate,
			"update": cmdClientUpdate, "delete": cmdClientDelete,
		})
	case "project":
		return dispatch(ctx, "project", rest, map[string]cmdFunc{
			"list": cmdProjectList, "create": cmdProjectCreate,
			"update": cmdProjectUpdate, "delete": cmdProjectDelete,
		})
	case "task":
		return dispatch(ctx, "task", rest, map[string]cmdFunc{
			"list": cmdTaskList, "create": cmdTaskCreate,
			"update": cmdTaskUpdate, "delete": cmdTaskDelete,
		})
	case "tag":
		return dispatch(ctx, "tag", rest, map[string]cmdFunc{
			"list": cmdTagList, "create": cmdTagCreate,
			"update": cmdTagUpdate, "delete": cmdTagDelete,
		})
	case "entry":
		return dispatch(ctx, "entry", rest, map[string]cmdFunc{
			"list": cmdEntryList, "current": cmdEntryCurrent,
			"start": cmdEntryStart, "stop": cmdEntryStop,
			"create": cmdEntryCreate, "update": cmdEntryUpdate,
			"delete": cmdEntryDelete,
		})
	case "report":
		return dispatch(ctx, "report", rest, map[string]cmdFunc{
			"summary": cmdReportSummary, "detailed": cmdReportDetailed,
			"pdf": cmdReportPDF,
		})
	case "invoice":
		return cmdInvoice(ctx, rest)
	default:
		return fmt.Errorf("unknown group %q\n\n%s", group, usage)
	}
}

type cmdFunc func(ctx context.Context, args []string) error

func dispatch(ctx context.Context, group string, args []string, cmds map[string]cmdFunc) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: toggl %s <%s>", group, strings.Join(keys(cmds), "|"))
	}
	sub := args[0]
	fn, ok := cmds[sub]
	if !ok {
		return fmt.Errorf("unknown %s command %q (have: %s)", group, sub, strings.Join(keys(cmds), ", "))
	}
	return fn(ctx, args[1:])
}

func keys(m map[string]cmdFunc) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func cmdWhoami(ctx context.Context) error {
	c, err := toggl.New()
	if err != nil {
		return err
	}
	me, err := c.Me(ctx)
	if err != nil {
		return err
	}
	ws, err := c.Workspaces(ctx)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"me": me, "workspaces": ws})
}

// errMissing is a small helper for required-flag validation.
func errMissing(flag string) error { return errors.New("missing required flag: " + flag) }
