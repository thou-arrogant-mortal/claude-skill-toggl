package toggl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Entries lists the user's time entries between start and end (inclusive).
// Dates may be "YYYY-MM-DD" or RFC3339. Both may be empty, in which case the
// API returns recent entries.
func (c *Client) Entries(ctx context.Context, start, end string) ([]TimeEntry, error) {
	q := url.Values{}
	if start != "" {
		q.Set("start_date", start)
	}
	if end != "" {
		q.Set("end_date", end)
	}
	var out []TimeEntry
	err := c.do(ctx, http.MethodGet, apiBase+"/me/time_entries"+query(q), nil, &out)
	return out, err
}

// CurrentEntry returns the running time entry, or nil if nothing is running.
func (c *Client) CurrentEntry(ctx context.Context) (*TimeEntry, error) {
	var out *TimeEntry
	if err := c.get(ctx, "/me/time_entries/current", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// EntryInput holds the mutable fields of a time entry. Pointer fields are sent
// only when non-nil so the struct serves both create and update.
type EntryInput struct {
	Description *string
	ProjectID   *int64
	TaskID      *int64
	Tags        []string // tag names; nil leaves tags unchanged on update
	Billable    *bool
	Start       *string // RFC3339
	Stop        *string // RFC3339
	Duration    *int64  // seconds; negative => running
}

func (in EntryInput) body(wsID int64) map[string]any {
	b := map[string]any{
		"workspace_id": wsID,
		"created_with": createdWith,
	}
	if in.Description != nil {
		b["description"] = *in.Description
	}
	if in.ProjectID != nil {
		if *in.ProjectID == 0 {
			b["project_id"] = nil
		} else {
			b["project_id"] = *in.ProjectID
		}
	}
	if in.TaskID != nil {
		if *in.TaskID == 0 {
			b["task_id"] = nil
		} else {
			b["task_id"] = *in.TaskID
		}
	}
	if in.Tags != nil {
		b["tags"] = in.Tags
	}
	if in.Billable != nil {
		b["billable"] = *in.Billable
	}
	if in.Start != nil {
		b["start"] = *in.Start
	}
	if in.Stop != nil {
		b["stop"] = *in.Stop
	}
	if in.Duration != nil {
		b["duration"] = *in.Duration
	}
	return b
}

// CreateEntry creates a completed or running time entry. For a running entry,
// set Duration to -1 and leave Stop nil. For a completed entry, set Start plus
// either Stop or a positive Duration.
func (c *Client) CreateEntry(ctx context.Context, wsID int64, in EntryInput) (*TimeEntry, error) {
	if in.Start == nil {
		now := time.Now().UTC().Format(time.RFC3339)
		in.Start = &now
	}
	var out TimeEntry
	err := c.post(ctx, fmt.Sprintf("/workspaces/%d/time_entries", wsID), in.body(wsID), &out)
	return &out, err
}

// StartEntry starts a new running time entry (duration = -1).
func (c *Client) StartEntry(ctx context.Context, wsID int64, in EntryInput) (*TimeEntry, error) {
	running := int64(-1)
	in.Duration = &running
	in.Stop = nil
	return c.CreateEntry(ctx, wsID, in)
}

// UpdateEntry updates a time entry.
func (c *Client) UpdateEntry(ctx context.Context, wsID, id int64, in EntryInput) (*TimeEntry, error) {
	var out TimeEntry
	err := c.put(ctx, fmt.Sprintf("/workspaces/%d/time_entries/%d", wsID, id), in.body(wsID), &out)
	return &out, err
}

// StopEntry stops a running time entry.
func (c *Client) StopEntry(ctx context.Context, wsID, id int64) (*TimeEntry, error) {
	var out TimeEntry
	err := c.do(ctx, http.MethodPatch,
		fmt.Sprintf("%s/workspaces/%d/time_entries/%d/stop", apiBase, wsID, id), nil, &out)
	return &out, err
}

// DeleteEntry deletes a time entry.
func (c *Client) DeleteEntry(ctx context.Context, wsID, id int64) error {
	return c.delete(ctx, fmt.Sprintf("/workspaces/%d/time_entries/%d", wsID, id))
}
