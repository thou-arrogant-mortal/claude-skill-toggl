package toggl

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ProjectFilter narrows a project listing.
type ProjectFilter struct {
	Active   *bool // nil = all
	ClientID int64 // 0 = any
}

// Projects lists projects in the workspace.
func (c *Client) Projects(ctx context.Context, wsID int64, f ProjectFilter) ([]Project, error) {
	q := url.Values{}
	if f.Active != nil {
		q.Set("active", strconv.FormatBool(*f.Active))
	}
	var out []Project
	if err := c.get(ctx, fmt.Sprintf("/workspaces/%d/projects%s", wsID, query(q)), &out); err != nil {
		return nil, err
	}
	if f.ClientID != 0 {
		filtered := out[:0]
		for _, p := range out {
			if p.ClientID != nil && *p.ClientID == f.ClientID {
				filtered = append(filtered, p)
			}
		}
		out = filtered
	}
	return out, nil
}

// ProjectInput holds the mutable fields of a project. Pointer fields are only
// sent when non-nil, so the same struct serves create and update.
type ProjectInput struct {
	Name             *string
	ClientID         *int64
	Color            *string
	Active           *bool
	IsPrivate        *bool
	Billable         *bool
	Rate             *float64
	Currency         *string
	EstimatedSeconds *int64
	StartDate        *string
}

func (in ProjectInput) body() map[string]any {
	b := map[string]any{}
	if in.Name != nil {
		b["name"] = *in.Name
	}
	if in.ClientID != nil {
		if *in.ClientID == 0 {
			b["client_id"] = nil // detach client
		} else {
			b["client_id"] = *in.ClientID
		}
	}
	if in.Color != nil {
		b["color"] = *in.Color
	}
	if in.Active != nil {
		b["active"] = *in.Active
	}
	if in.IsPrivate != nil {
		b["is_private"] = *in.IsPrivate
	}
	if in.Billable != nil {
		b["billable"] = *in.Billable
	}
	if in.Rate != nil {
		b["rate"] = *in.Rate
	}
	if in.Currency != nil {
		b["currency"] = *in.Currency
	}
	if in.EstimatedSeconds != nil {
		b["estimated_seconds"] = *in.EstimatedSeconds
	}
	if in.StartDate != nil {
		b["start_date"] = *in.StartDate
	}
	return b
}

// CreateProject creates a project. Name is required.
func (c *Client) CreateProject(ctx context.Context, wsID int64, in ProjectInput) (*Project, error) {
	var out Project
	err := c.post(ctx, fmt.Sprintf("/workspaces/%d/projects", wsID), in.body(), &out)
	return &out, err
}

// UpdateProject updates a project.
func (c *Client) UpdateProject(ctx context.Context, wsID, id int64, in ProjectInput) (*Project, error) {
	var out Project
	err := c.put(ctx, fmt.Sprintf("/workspaces/%d/projects/%d", wsID, id), in.body(), &out)
	return &out, err
}

// DeleteProject deletes a project.
func (c *Client) DeleteProject(ctx context.Context, wsID, id int64) error {
	return c.delete(ctx, fmt.Sprintf("/workspaces/%d/projects/%d", wsID, id))
}

// ResolveProjectID accepts a numeric ID or a project name (case-insensitive)
// and returns the numeric ID. An empty ref returns 0, nil.
func (c *Client) ResolveProjectID(ctx context.Context, wsID int64, ref string) (int64, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return 0, nil
	}
	if id, ok := parseID(ref); ok {
		return id, nil
	}
	projects, err := c.Projects(ctx, wsID, ProjectFilter{})
	if err != nil {
		return 0, err
	}
	var matches []Project
	for _, p := range projects {
		if strings.EqualFold(p.Name, ref) {
			matches = append(matches, p)
		}
	}
	switch len(matches) {
	case 0:
		return 0, fmt.Errorf("no project named %q in workspace %d", ref, wsID)
	case 1:
		return matches[0].ID, nil
	default:
		return 0, fmt.Errorf("project name %q is ambiguous (%d matches); pass a numeric ID instead", ref, len(matches))
	}
}
