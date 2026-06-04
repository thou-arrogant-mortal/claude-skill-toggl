package main

import (
	"context"

	"github.com/thou-arrogant-mortal/claude-skill-toggl/internal/toggl"
)

func cmdTaskList(ctx context.Context, args []string) error {
	fs, ws := flagSet("task list")
	project := fs.String("project", "", "project name or ID (required)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *project == "" {
		return errMissing("--project")
	}
	pid, err := c.ResolveProjectID(ctx, wsID, *project)
	if err != nil {
		return err
	}
	tasks, err := c.Tasks(ctx, wsID, pid)
	if err != nil {
		return err
	}
	return printJSON(tasks)
}

func cmdTaskCreate(ctx context.Context, args []string) error {
	fs, ws := flagSet("task create")
	project := fs.String("project", "", "project name or ID (required)")
	name := fs.String("name", "", "task name (required)")
	estimate := fs.String("estimate", "", "time estimate, e.g. 8h")
	userID := fs.Int64("user-id", 0, "assignee user ID")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *project == "" {
		return errMissing("--project")
	}
	if *name == "" {
		return errMissing("--name")
	}
	pid, err := c.ResolveProjectID(ctx, wsID, *project)
	if err != nil {
		return err
	}
	seen := setFlags(fs)
	in := toggl.TaskInput{Name: name, UserID: int64PtrIf(seen, "user-id", *userID)}
	if *estimate != "" {
		secs, err := parseDuration(*estimate)
		if err != nil {
			return err
		}
		in.EstimatedSeconds = &secs
	}
	t, err := c.CreateTask(ctx, wsID, pid, in)
	if err != nil {
		return err
	}
	return printJSON(t)
}

func cmdTaskUpdate(ctx context.Context, args []string) error {
	fs, ws := flagSet("task update")
	project := fs.String("project", "", "project name or ID (required)")
	id := fs.Int64("id", 0, "task ID (required)")
	name := fs.String("name", "", "new name")
	active := fs.Bool("active", true, "active (set --active=false to mark done)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *project == "" {
		return errMissing("--project")
	}
	if *id == 0 {
		return errMissing("--id")
	}
	pid, err := c.ResolveProjectID(ctx, wsID, *project)
	if err != nil {
		return err
	}
	seen := setFlags(fs)
	in := toggl.TaskInput{Name: strPtrIf(seen, "name", *name), Active: boolPtrIf(seen, "active", *active)}
	t, err := c.UpdateTask(ctx, wsID, pid, *id, in)
	if err != nil {
		return err
	}
	return printJSON(t)
}

func cmdTaskDelete(ctx context.Context, args []string) error {
	fs, ws := flagSet("task delete")
	project := fs.String("project", "", "project name or ID (required)")
	id := fs.Int64("id", 0, "task ID (required)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *project == "" {
		return errMissing("--project")
	}
	if *id == 0 {
		return errMissing("--id")
	}
	pid, err := c.ResolveProjectID(ctx, wsID, *project)
	if err != nil {
		return err
	}
	if err := c.DeleteTask(ctx, wsID, pid, *id); err != nil {
		return err
	}
	return printJSON(map[string]any{"deleted": *id})
}
