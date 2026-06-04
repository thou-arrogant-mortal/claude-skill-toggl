// Package toggl is a thin client for the Toggl Track API (v9 + Reports v3).
//
// Authentication uses HTTP Basic auth with the API token as the username and
// the literal string "api_token" as the password, as documented at
// https://engineering.toggl.com/docs/authentication.
//
// The token is read from the TOGGL_API_KEY environment variable. The active
// workspace defaults to the user's default workspace and can be overridden with
// the TOGGL_WORKSPACE_ID environment variable or a per-call argument.
package toggl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	apiBase     = "https://api.track.toggl.com/api/v9"
	reportsBase = "https://api.track.toggl.com/reports/api/v3"
	// createdWith identifies entries created by this tool in the Toggl UI.
	createdWith = "claude-skill-toggl"
)

// Client talks to the Toggl Track API.
type Client struct {
	token       string
	httpClient  *http.Client
	workspaceID int64
}

// APIError is returned for non-2xx responses and carries the status code and
// the raw response body so callers (and Claude) can see exactly what failed.
type APIError struct {
	StatusCode int
	Method     string
	URL        string
	Body       string
}

func (e *APIError) Error() string {
	body := strings.TrimSpace(e.Body)
	if body == "" {
		body = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("toggl: %s %s -> HTTP %d: %s", e.Method, e.URL, e.StatusCode, body)
}

// New builds a Client. The token is read from TOGGL_API_KEY. If the env var is
// empty an error is returned with guidance on how to set it.
func New() (*Client, error) {
	token := strings.TrimSpace(os.Getenv("TOGGL_API_KEY"))
	if token == "" {
		return nil, fmt.Errorf("TOGGL_API_KEY is not set: add it to the \"env\" block of your Claude settings.json (see docs/INSTALL.md)")
	}
	return &Client{
		token:      token,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}, nil
}

// WorkspaceID resolves the active workspace, in priority order:
//  1. an explicit override (TOGGL_WORKSPACE_ID env var),
//  2. a value already cached on the client,
//  3. the user's default workspace from /me.
func (c *Client) WorkspaceID(ctx context.Context) (int64, error) {
	if env := strings.TrimSpace(os.Getenv("TOGGL_WORKSPACE_ID")); env != "" {
		var id int64
		if _, err := fmt.Sscan(env, &id); err == nil && id > 0 {
			return id, nil
		}
	}
	if c.workspaceID > 0 {
		return c.workspaceID, nil
	}
	me, err := c.Me(ctx)
	if err != nil {
		return 0, err
	}
	c.workspaceID = me.DefaultWorkspaceID
	return c.workspaceID, nil
}

// SetWorkspaceID caches an explicit workspace on the client.
func (c *Client) SetWorkspaceID(id int64) { c.workspaceID = id }

// do performs an authenticated request. body may be nil. The decoded response
// is written into out (which may be nil to discard). raw, when non-nil, is
// filled with the raw response bytes instead (used for binary report exports).
func (c *Client) do(ctx context.Context, method, fullURL string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
		reader = bytes.NewReader(buf)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reader)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.token, "api_token")
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("toggl: %s %s: %w", method, fullURL, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Method: method, URL: fullURL, Body: string(data)}
	}

	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response from %s: %w (body: %s)", fullURL, err, truncate(string(data), 200))
		}
	}
	return nil
}

// doRaw is like do but returns the raw response bytes (for PDF/CSV exports).
func (c *Client) doRaw(ctx context.Context, method, fullURL string, body any) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, fullURL, reader)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.token, "api_token")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Method: method, URL: fullURL, Body: string(data)}
	}
	return data, nil
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	return c.do(ctx, http.MethodGet, apiBase+path, nil, out)
}

func (c *Client) post(ctx context.Context, path string, body, out any) error {
	return c.do(ctx, http.MethodPost, apiBase+path, body, out)
}

func (c *Client) put(ctx context.Context, path string, body, out any) error {
	return c.do(ctx, http.MethodPut, apiBase+path, body, out)
}

func (c *Client) delete(ctx context.Context, path string) error {
	return c.do(ctx, http.MethodDelete, apiBase+path, nil, nil)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func query(values url.Values) string {
	if len(values) == 0 {
		return ""
	}
	return "?" + values.Encode()
}
