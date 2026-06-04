package main

import (
	"context"

	"github.com/thou-arrogant-mortal/claude-skill-toggl/internal/toggl"
)

func cmdProjectList(ctx context.Context, args []string) error {
	fs, ws := flagSet("project list")
	client := fs.String("client", "", "filter by client name or ID")
	active := fs.Bool("active", false, "only active projects")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	seen := setFlags(fs)
	var clientID int64
	if *client != "" {
		if clientID, err = c.ResolveClientID(ctx, wsID, *client); err != nil {
			return err
		}
	}
	f := toggl.ProjectFilter{ClientID: clientID, Active: boolPtrIf(seen, "active", *active)}
	projects, err := c.Projects(ctx, wsID, f)
	if err != nil {
		return err
	}
	return printJSON(projects)
}

func cmdProjectCreate(ctx context.Context, args []string) error {
	fs, ws := flagSet("project create")
	name := fs.String("name", "", "project name (required)")
	client := fs.String("client", "", "client name or ID")
	color := fs.String("color", "", "hex color, e.g. #525266")
	billable := fs.Bool("billable", false, "mark billable")
	private := fs.Bool("private", true, "private project")
	active := fs.Bool("active", true, "create as active (set --active=false to archive)")
	rate := fs.Float64("rate", 0, "hourly rate")
	currency := fs.String("currency", "", "currency code, e.g. EUR")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *name == "" {
		return errMissing("--name")
	}
	seen := setFlags(fs)
	activeVal := *active // always send active on create (API defaults to false otherwise)
	in := toggl.ProjectInput{
		Name:      name,
		Color:     strPtrIf(seen, "color", *color),
		Billable:  boolPtrIf(seen, "billable", *billable),
		IsPrivate: boolPtrIf(seen, "private", *private),
		Active:    &activeVal,
		Rate:      floatPtrIf(seen, "rate", *rate),
		Currency:  strPtrIf(seen, "currency", *currency),
	}
	if *client != "" {
		cid, err := c.ResolveClientID(ctx, wsID, *client)
		if err != nil {
			return err
		}
		in.ClientID = &cid
	}
	p, err := c.CreateProject(ctx, wsID, in)
	if err != nil {
		return err
	}
	return printJSON(p)
}

func cmdProjectUpdate(ctx context.Context, args []string) error {
	fs, ws := flagSet("project update")
	id := fs.Int64("id", 0, "project ID (required)")
	name := fs.String("name", "", "new name")
	client := fs.String("client", "", "client name or ID (empty string detaches)")
	color := fs.String("color", "", "hex color")
	billable := fs.Bool("billable", false, "billable")
	active := fs.Bool("active", true, "active (set --active=false to archive)")
	rate := fs.Float64("rate", 0, "hourly rate")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *id == 0 {
		return errMissing("--id")
	}
	seen := setFlags(fs)
	in := toggl.ProjectInput{
		Name:     strPtrIf(seen, "name", *name),
		Color:    strPtrIf(seen, "color", *color),
		Billable: boolPtrIf(seen, "billable", *billable),
		Active:   boolPtrIf(seen, "active", *active),
		Rate:     floatPtrIf(seen, "rate", *rate),
	}
	if seen["client"] {
		var cid int64
		if *client != "" {
			if cid, err = c.ResolveClientID(ctx, wsID, *client); err != nil {
				return err
			}
		}
		in.ClientID = &cid // 0 => detach
	}
	p, err := c.UpdateProject(ctx, wsID, *id, in)
	if err != nil {
		return err
	}
	return printJSON(p)
}

func cmdProjectDelete(ctx context.Context, args []string) error {
	fs, ws := flagSet("project delete")
	id := fs.Int64("id", 0, "project ID (required)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *id == 0 {
		return errMissing("--id")
	}
	if err := c.DeleteProject(ctx, wsID, *id); err != nil {
		return err
	}
	return printJSON(map[string]any{"deleted": *id})
}
