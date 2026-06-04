package main

import (
	"context"
	"fmt"

	"github.com/thou-arrogant-mortal/claude-skill-toggl/internal/toggl"
)

func cmdEntryList(ctx context.Context, args []string) error {
	fs, ws := flagSet("entry list")
	start := fs.String("start", "", "start date YYYY-MM-DD (default: 30 days of recent entries)")
	end := fs.String("end", "", "end date YYYY-MM-DD")
	c, _, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	entries, err := c.Entries(ctx, *start, *end)
	if err != nil {
		return err
	}
	return printJSON(entries)
}

func cmdEntryCurrent(ctx context.Context, args []string) error {
	fs, ws := flagSet("entry current")
	c, _, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	e, err := c.CurrentEntry(ctx)
	if err != nil {
		return err
	}
	if e == nil {
		return printJSON(map[string]any{"running": false})
	}
	return printJSON(e)
}

// resolveEntryRefs resolves a project ref and tag refs into an EntryInput's
// ProjectID / Tags fields. Empty refs are left unset.
func resolveEntryRefs(ctx context.Context, c *toggl.Client, wsID int64, project, tagsCSV string, createTags bool, seen map[string]bool, in *toggl.EntryInput) error {
	if seen["project"] {
		pid, err := c.ResolveProjectID(ctx, wsID, project)
		if err != nil {
			return err
		}
		in.ProjectID = &pid // 0 => detach
	}
	if seen["tags"] {
		names, err := c.ResolveTagNames(ctx, wsID, splitCSV(tagsCSV), createTags)
		if err != nil {
			return err
		}
		if names == nil {
			names = []string{} // explicit clear
		}
		in.Tags = names
	}
	return nil
}

func cmdEntryStart(ctx context.Context, args []string) error {
	fs, ws := flagSet("entry start")
	desc := fs.String("description", "", "entry description")
	project := fs.String("project", "", "project name or ID")
	tags := fs.String("tags", "", "comma-separated tag names or IDs")
	billable := fs.Bool("billable", false, "mark billable")
	createTags := fs.Bool("create-tags", false, "create tags that do not exist yet")
	start := fs.String("start", "", "start time (default: now)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	seen := setFlags(fs)
	in := toggl.EntryInput{
		Description: strPtrIf(seen, "description", *desc),
		Billable:    boolPtrIf(seen, "billable", *billable),
	}
	if *start != "" {
		st, err := parseTime(*start)
		if err != nil {
			return err
		}
		in.Start = &st
	}
	if err := resolveEntryRefs(ctx, c, wsID, *project, *tags, *createTags, seen, &in); err != nil {
		return err
	}
	e, err := c.StartEntry(ctx, wsID, in)
	if err != nil {
		return err
	}
	return printJSON(e)
}

func cmdEntryStop(ctx context.Context, args []string) error {
	fs, ws := flagSet("entry stop")
	id := fs.Int64("id", 0, "entry ID (default: the currently running entry)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	target := *id
	if target == 0 {
		cur, err := c.CurrentEntry(ctx)
		if err != nil {
			return err
		}
		if cur == nil {
			return fmt.Errorf("no time entry is currently running")
		}
		target = cur.ID
	}
	e, err := c.StopEntry(ctx, wsID, target)
	if err != nil {
		return err
	}
	return printJSON(e)
}

func cmdEntryCreate(ctx context.Context, args []string) error {
	fs, ws := flagSet("entry create")
	desc := fs.String("description", "", "entry description")
	project := fs.String("project", "", "project name or ID")
	tags := fs.String("tags", "", "comma-separated tag names or IDs")
	billable := fs.Bool("billable", false, "mark billable")
	createTags := fs.Bool("create-tags", false, "create tags that do not exist yet")
	start := fs.String("start", "", "start time (required), RFC3339 or \"YYYY-MM-DD HH:MM\"")
	stop := fs.String("stop", "", "stop time (use this or --duration)")
	duration := fs.String("duration", "", "duration, e.g. 1h30m or seconds (use this or --stop)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *start == "" {
		return errMissing("--start")
	}
	if *stop == "" && *duration == "" {
		return fmt.Errorf("provide either --stop or --duration")
	}
	st, err := parseTime(*start)
	if err != nil {
		return err
	}
	seen := setFlags(fs)
	in := toggl.EntryInput{
		Description: strPtrIf(seen, "description", *desc),
		Billable:    boolPtrIf(seen, "billable", *billable),
		Start:       &st,
	}
	if *stop != "" {
		sp, err := parseTime(*stop)
		if err != nil {
			return err
		}
		in.Stop = &sp
	} else {
		secs, err := parseDuration(*duration)
		if err != nil {
			return err
		}
		in.Duration = &secs
	}
	if err := resolveEntryRefs(ctx, c, wsID, *project, *tags, *createTags, seen, &in); err != nil {
		return err
	}
	e, err := c.CreateEntry(ctx, wsID, in)
	if err != nil {
		return err
	}
	return printJSON(e)
}

func cmdEntryUpdate(ctx context.Context, args []string) error {
	fs, ws := flagSet("entry update")
	id := fs.Int64("id", 0, "entry ID (required)")
	desc := fs.String("description", "", "new description")
	project := fs.String("project", "", "project name or ID (empty detaches)")
	tags := fs.String("tags", "", "comma-separated tags (replaces existing; empty clears)")
	billable := fs.Bool("billable", false, "billable")
	createTags := fs.Bool("create-tags", false, "create tags that do not exist yet")
	start := fs.String("start", "", "new start time")
	stop := fs.String("stop", "", "new stop time")
	duration := fs.String("duration", "", "new duration, e.g. 2h")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *id == 0 {
		return errMissing("--id")
	}
	seen := setFlags(fs)
	in := toggl.EntryInput{
		Description: strPtrIf(seen, "description", *desc),
		Billable:    boolPtrIf(seen, "billable", *billable),
	}
	if seen["start"] {
		st, err := parseTime(*start)
		if err != nil {
			return err
		}
		in.Start = &st
	}
	if seen["stop"] {
		sp, err := parseTime(*stop)
		if err != nil {
			return err
		}
		in.Stop = &sp
	}
	if seen["duration"] {
		secs, err := parseDuration(*duration)
		if err != nil {
			return err
		}
		in.Duration = &secs
	}
	if err := resolveEntryRefs(ctx, c, wsID, *project, *tags, *createTags, seen, &in); err != nil {
		return err
	}
	e, err := c.UpdateEntry(ctx, wsID, *id, in)
	if err != nil {
		return err
	}
	return printJSON(e)
}

func cmdEntryDelete(ctx context.Context, args []string) error {
	fs, ws := flagSet("entry delete")
	id := fs.Int64("id", 0, "entry ID (required)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *id == 0 {
		return errMissing("--id")
	}
	if err := c.DeleteEntry(ctx, wsID, *id); err != nil {
		return err
	}
	return printJSON(map[string]any{"deleted": *id})
}
