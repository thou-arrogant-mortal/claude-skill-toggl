package toggl

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// Clients lists clients in the workspace. status may be "active", "archived",
// or "" (both).
func (c *Client) Clients(ctx context.Context, wsID int64, status string) ([]ClientRecord, error) {
	q := url.Values{}
	if status != "" {
		q.Set("status", status)
	}
	var out []ClientRecord
	err := c.get(ctx, fmt.Sprintf("/workspaces/%d/clients%s", wsID, query(q)), &out)
	return out, err
}

// CreateClient creates a client.
func (c *Client) CreateClient(ctx context.Context, wsID int64, name, notes string) (*ClientRecord, error) {
	body := map[string]any{"name": name, "wid": wsID}
	if notes != "" {
		body["notes"] = notes
	}
	var out ClientRecord
	err := c.post(ctx, fmt.Sprintf("/workspaces/%d/clients", wsID), body, &out)
	return &out, err
}

// UpdateClient updates a client's mutable fields. Only non-nil fields are sent.
func (c *Client) UpdateClient(ctx context.Context, wsID, id int64, name, notes *string) (*ClientRecord, error) {
	body := map[string]any{}
	if name != nil {
		body["name"] = *name
	}
	if notes != nil {
		body["notes"] = *notes
	}
	var out ClientRecord
	err := c.put(ctx, fmt.Sprintf("/workspaces/%d/clients/%d", wsID, id), body, &out)
	return &out, err
}

// DeleteClient deletes a client.
func (c *Client) DeleteClient(ctx context.Context, wsID, id int64) error {
	return c.delete(ctx, fmt.Sprintf("/workspaces/%d/clients/%d", wsID, id))
}

// ResolveClientID accepts either a numeric ID or a client name and returns the
// numeric ID. Name matching is case-insensitive. An empty ref returns 0, nil.
func (c *Client) ResolveClientID(ctx context.Context, wsID int64, ref string) (int64, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return 0, nil
	}
	if id, ok := parseID(ref); ok {
		return id, nil
	}
	clients, err := c.Clients(ctx, wsID, "")
	if err != nil {
		return 0, err
	}
	for _, cl := range clients {
		if strings.EqualFold(cl.Name, ref) {
			return cl.ID, nil
		}
	}
	return 0, fmt.Errorf("no client named %q in workspace %d", ref, wsID)
}
