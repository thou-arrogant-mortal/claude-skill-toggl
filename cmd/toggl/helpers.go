package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/thou-arrogant-mortal/claude-skill-toggl/internal/toggl"
)

// printJSON writes v to stdout as indented JSON.
func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// flagSet builds a named flag set and registers the common --workspace flag.
// The returned pointer holds the workspace override (0 = use default).
func flagSet(name string) (*flag.FlagSet, *int64) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	ws := fs.Int64("workspace", 0, "workspace ID (default: your default workspace or $TOGGL_WORKSPACE_ID)")
	return fs, ws
}

// setup parses args, builds an authenticated client, and resolves the active
// workspace ID (honouring the --workspace override).
func setup(ctx context.Context, fs *flag.FlagSet, wsOverride *int64, args []string) (*toggl.Client, int64, error) {
	if err := fs.Parse(args); err != nil {
		return nil, 0, err
	}
	c, err := toggl.New()
	if err != nil {
		return nil, 0, err
	}
	if *wsOverride > 0 {
		c.SetWorkspaceID(*wsOverride)
		return c, *wsOverride, nil
	}
	wsID, err := c.WorkspaceID(ctx)
	if err != nil {
		return nil, 0, err
	}
	return c, wsID, nil
}

// strPtr returns a pointer to s if it was explicitly set on the command line,
// else nil. It inspects which flags were Visit-ed so "" can be sent on purpose.
func setFlags(fs *flag.FlagSet) map[string]bool {
	seen := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	return seen
}

func strPtrIf(seen map[string]bool, name, val string) *string {
	if seen[name] {
		v := val
		return &v
	}
	return nil
}

func boolPtrIf(seen map[string]bool, name string, val bool) *bool {
	if seen[name] {
		v := val
		return &v
	}
	return nil
}

func int64PtrIf(seen map[string]bool, name string, val int64) *int64 {
	if seen[name] {
		v := val
		return &v
	}
	return nil
}

func floatPtrIf(seen map[string]bool, name string, val float64) *float64 {
	if seen[name] {
		v := val
		return &v
	}
	return nil
}

// splitCSV splits "a,b,c" into a trimmed, non-empty slice.
func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseTime accepts RFC3339, "YYYY-MM-DD HH:MM", "YYYY-MM-DDTHH:MM", or
// "YYYY-MM-DD" (midnight). Local-time inputs are interpreted in the machine's
// time zone and returned as RFC3339. Empty input returns "".
func parseTime(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02T15:04",
		"2006-01-02",
	}
	for _, l := range layouts {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t.Format(time.RFC3339), nil
		}
	}
	return "", fmt.Errorf("cannot parse time %q (use RFC3339 or \"YYYY-MM-DD HH:MM\")", s)
}

// parseDuration accepts a Go duration ("1h30m", "45m") or a bare integer number
// of seconds, and returns whole seconds.
func parseDuration(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	if d, err := time.ParseDuration(s); err == nil {
		return int64(d.Seconds()), nil
	}
	var secs int64
	if _, err := fmt.Sscan(s, &secs); err == nil {
		return secs, nil
	}
	return 0, fmt.Errorf("cannot parse duration %q (use \"1h30m\" or seconds)", s)
}

// today returns today's date as YYYY-MM-DD in local time.
func today() string { return time.Now().Format("2006-01-02") }

// firstOfMonth returns the first day of the current month, YYYY-MM-DD.
func firstOfMonth() string {
	n := time.Now()
	return time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
}
