package toggl

import "context"

// Me is the authenticated user, as returned by GET /me.
type Me struct {
	ID                 int64  `json:"id"`
	Email              string `json:"email"`
	Fullname           string `json:"fullname"`
	Timezone           string `json:"timezone"`
	DefaultWorkspaceID int64  `json:"default_workspace_id"`
}

// Workspace is a Toggl workspace.
type Workspace struct {
	ID              int64  `json:"id"`
	OrganizationID  int64  `json:"organization_id"`
	Name            string `json:"name"`
	Premium         bool   `json:"premium"`
	Admin           bool   `json:"admin"`
	DefaultCurrency string `json:"default_currency"`
}

// ClientRecord is a Toggl client (customer) record. It is named ClientRecord
// rather than Client to avoid colliding with the API Client type in this
// package.
type ClientRecord struct {
	ID       int64  `json:"id"`
	WID      int64  `json:"wid"`
	Name     string `json:"name"`
	Notes    string `json:"notes,omitempty"`
	Archived bool   `json:"archived"`
	At       string `json:"at,omitempty"`
}

// Project is a Toggl project.
type Project struct {
	ID               int64    `json:"id"`
	WorkspaceID      int64    `json:"workspace_id"`
	ClientID         *int64   `json:"client_id"`
	ClientName       *string  `json:"client_name,omitempty"`
	Name             string   `json:"name"`
	IsPrivate        bool     `json:"is_private"`
	Active           bool     `json:"active"`
	Color            string   `json:"color,omitempty"`
	Billable         *bool    `json:"billable,omitempty"`
	Rate             *float64 `json:"rate,omitempty"`
	Currency         *string  `json:"currency,omitempty"`
	EstimatedSeconds *int64   `json:"estimated_seconds,omitempty"`
	ActualSeconds    *int64   `json:"actual_seconds,omitempty"`
	StartDate        string   `json:"start_date,omitempty"`
	Status           string   `json:"status,omitempty"`
	At               string   `json:"at,omitempty"`
}

// Task is a Toggl task belonging to a project (premium feature).
type Task struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	WorkspaceID      int64  `json:"workspace_id"`
	ProjectID        int64  `json:"project_id"`
	UserID           *int64 `json:"user_id,omitempty"`
	EstimatedSeconds *int64 `json:"estimated_seconds,omitempty"`
	Active           bool   `json:"active"`
	At               string `json:"at,omitempty"`
}

// Tag is a Toggl tag.
type Tag struct {
	ID          int64  `json:"id"`
	WorkspaceID int64  `json:"workspace_id"`
	Name        string `json:"name"`
	At          string `json:"at,omitempty"`
}

// TimeEntry is a single time entry. A negative Duration means the entry is
// currently running (the magnitude has no meaning; the API uses -1 for new
// running entries).
type TimeEntry struct {
	ID          int64    `json:"id"`
	WorkspaceID int64    `json:"workspace_id"`
	ProjectID   *int64   `json:"project_id"`
	TaskID      *int64   `json:"task_id"`
	UserID      int64    `json:"user_id"`
	Billable    bool     `json:"billable"`
	Start       string   `json:"start"`
	Stop        string   `json:"stop,omitempty"`
	Duration    int64    `json:"duration"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	TagIDs      []int64  `json:"tag_ids,omitempty"`
	At          string   `json:"at,omitempty"`
}

// Running reports whether the entry is currently running.
func (t TimeEntry) Running() bool { return t.Duration < 0 }

// Me returns the authenticated user.
func (c *Client) Me(ctx context.Context) (*Me, error) {
	var me Me
	if err := c.get(ctx, "/me", &me); err != nil {
		return nil, err
	}
	return &me, nil
}

// Workspaces lists the workspaces the user belongs to.
func (c *Client) Workspaces(ctx context.Context) ([]Workspace, error) {
	var ws []Workspace
	if err := c.get(ctx, "/workspaces", &ws); err != nil {
		return nil, err
	}
	return ws, nil
}
