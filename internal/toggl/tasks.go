package toggl

import (
	"context"
	"fmt"
)

// Tasks lists tasks for a project. Tasks are a premium (paid workspace)
// feature; on free workspaces these endpoints return HTTP 402.
func (c *Client) Tasks(ctx context.Context, wsID, projectID int64) ([]Task, error) {
	var out []Task
	err := c.get(ctx, fmt.Sprintf("/workspaces/%d/projects/%d/tasks", wsID, projectID), &out)
	return out, err
}

// TaskInput holds the mutable fields of a task.
type TaskInput struct {
	Name             *string
	Active           *bool
	EstimatedSeconds *int64
	UserID           *int64
}

func (in TaskInput) body() map[string]any {
	b := map[string]any{}
	if in.Name != nil {
		b["name"] = *in.Name
	}
	if in.Active != nil {
		b["active"] = *in.Active
	}
	if in.EstimatedSeconds != nil {
		b["estimated_seconds"] = *in.EstimatedSeconds
	}
	if in.UserID != nil {
		b["user_id"] = *in.UserID
	}
	return b
}

// CreateTask creates a task under a project.
func (c *Client) CreateTask(ctx context.Context, wsID, projectID int64, in TaskInput) (*Task, error) {
	var out Task
	err := c.post(ctx, fmt.Sprintf("/workspaces/%d/projects/%d/tasks", wsID, projectID), in.body(), &out)
	return &out, err
}

// UpdateTask updates a task.
func (c *Client) UpdateTask(ctx context.Context, wsID, projectID, id int64, in TaskInput) (*Task, error) {
	var out Task
	err := c.put(ctx, fmt.Sprintf("/workspaces/%d/projects/%d/tasks/%d", wsID, projectID, id), in.body(), &out)
	return &out, err
}

// DeleteTask deletes a task.
func (c *Client) DeleteTask(ctx context.Context, wsID, projectID, id int64) error {
	return c.delete(ctx, fmt.Sprintf("/workspaces/%d/projects/%d/tasks/%d", wsID, projectID, id))
}
