package main

import "context"

func cmdTagList(ctx context.Context, args []string) error {
	fs, ws := flagSet("tag list")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	tags, err := c.Tags(ctx, wsID)
	if err != nil {
		return err
	}
	return printJSON(tags)
}

func cmdTagCreate(ctx context.Context, args []string) error {
	fs, ws := flagSet("tag create")
	name := fs.String("name", "", "tag name (required)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *name == "" {
		return errMissing("--name")
	}
	t, err := c.CreateTag(ctx, wsID, *name)
	if err != nil {
		return err
	}
	return printJSON(t)
}

func cmdTagUpdate(ctx context.Context, args []string) error {
	fs, ws := flagSet("tag update")
	id := fs.Int64("id", 0, "tag ID (required)")
	name := fs.String("name", "", "new name (required)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *id == 0 {
		return errMissing("--id")
	}
	if *name == "" {
		return errMissing("--name")
	}
	t, err := c.UpdateTag(ctx, wsID, *id, *name)
	if err != nil {
		return err
	}
	return printJSON(t)
}

func cmdTagDelete(ctx context.Context, args []string) error {
	fs, ws := flagSet("tag delete")
	id := fs.Int64("id", 0, "tag ID (required)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *id == 0 {
		return errMissing("--id")
	}
	if err := c.DeleteTag(ctx, wsID, *id); err != nil {
		return err
	}
	return printJSON(map[string]any{"deleted": *id})
}
