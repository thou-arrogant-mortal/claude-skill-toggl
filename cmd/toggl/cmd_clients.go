package main

import "context"

func cmdClientList(ctx context.Context, args []string) error {
	fs, ws := flagSet("client list")
	status := fs.String("status", "", `filter: "active", "archived", or "" for both`)
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	clients, err := c.Clients(ctx, wsID, *status)
	if err != nil {
		return err
	}
	return printJSON(clients)
}

func cmdClientCreate(ctx context.Context, args []string) error {
	fs, ws := flagSet("client create")
	name := fs.String("name", "", "client name (required)")
	notes := fs.String("notes", "", "optional notes")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *name == "" {
		return errMissing("--name")
	}
	cl, err := c.CreateClient(ctx, wsID, *name, *notes)
	if err != nil {
		return err
	}
	return printJSON(cl)
}

func cmdClientUpdate(ctx context.Context, args []string) error {
	fs, ws := flagSet("client update")
	id := fs.Int64("id", 0, "client ID (required)")
	name := fs.String("name", "", "new name")
	notes := fs.String("notes", "", "new notes")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *id == 0 {
		return errMissing("--id")
	}
	seen := setFlags(fs)
	cl, err := c.UpdateClient(ctx, wsID, *id,
		strPtrIf(seen, "name", *name), strPtrIf(seen, "notes", *notes))
	if err != nil {
		return err
	}
	return printJSON(cl)
}

func cmdClientDelete(ctx context.Context, args []string) error {
	fs, ws := flagSet("client delete")
	id := fs.Int64("id", 0, "client ID (required)")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	if *id == 0 {
		return errMissing("--id")
	}
	if err := c.DeleteClient(ctx, wsID, *id); err != nil {
		return err
	}
	return printJSON(map[string]any{"deleted": *id})
}
