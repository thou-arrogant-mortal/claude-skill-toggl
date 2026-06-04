package toggl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// ReportFilter is the common filter for Reports API v3 queries. Dates are
// "YYYY-MM-DD".
type ReportFilter struct {
	StartDate  string
	EndDate    string
	ProjectIDs []int64
	ClientIDs  []int64
	UserIDs    []int64
	TagIDs     []int64
	Billable   *bool
	Rounding   *int
}

func (f ReportFilter) body() map[string]any {
	b := map[string]any{
		"start_date": f.StartDate,
		"end_date":   f.EndDate,
	}
	if len(f.ProjectIDs) > 0 {
		b["project_ids"] = f.ProjectIDs
	}
	if len(f.ClientIDs) > 0 {
		b["client_ids"] = f.ClientIDs
	}
	if len(f.UserIDs) > 0 {
		b["user_ids"] = f.UserIDs
	}
	if len(f.TagIDs) > 0 {
		b["tag_ids"] = f.TagIDs
	}
	if f.Billable != nil {
		b["billable"] = *f.Billable
	}
	return b
}

// SummaryGroup is one group in a summary report (e.g. one project).
type SummaryGroup struct {
	ID        *int64            `json:"id"`
	SubGroups []SummarySubGroup `json:"sub_groups"`
}

// SummarySubGroup is one row within a summary group.
type SummarySubGroup struct {
	ID      *int64 `json:"id"`
	Title   string `json:"title"`
	Seconds int64  `json:"seconds"`
}

// SummaryReport is the response of the summary endpoint.
type SummaryReport struct {
	Groups []SummaryGroup `json:"groups"`
}

// Summary fetches a summary report grouped by projects -> time entries.
func (c *Client) Summary(ctx context.Context, wsID int64, f ReportFilter) (*SummaryReport, error) {
	body := f.body()
	body["grouping"] = "projects"
	body["sub_grouping"] = "time_entries"
	url := fmt.Sprintf("%s/workspace/%d/summary/time_entries", reportsBase, wsID)
	data, _, err := c.reportsRequest(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}
	var out SummaryReport
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode summary report: %w", err)
	}
	return &out, nil
}

// DetailedRow is one row of a detailed report. A row aggregates one or more
// underlying time-entry segments that share description/project/etc.
type DetailedRow struct {
	UserID      int64              `json:"user_id"`
	Username    string             `json:"username"`
	ProjectID   *int64             `json:"project_id"`
	TaskID      *int64             `json:"task_id"`
	Description string             `json:"description"`
	TagIDs      []int64            `json:"tag_ids"`
	Currency    string             `json:"currency"`
	Billable    bool               `json:"billable"`
	TimeEntries []DetailedRowEntry `json:"time_entries"`
	RowNumber   int64              `json:"row_number"`
}

// DetailedRowEntry is a single segment inside a detailed row.
type DetailedRowEntry struct {
	ID      int64  `json:"id"`
	Seconds int64  `json:"seconds"`
	Start   string `json:"start"`
	Stop    string `json:"stop"`
	At      string `json:"at"`
}

// Seconds totals the segments in a detailed row.
func (r DetailedRow) Seconds() int64 {
	var total int64
	for _, e := range r.TimeEntries {
		total += e.Seconds
	}
	return total
}

// Detailed fetches a detailed report, following pagination until all rows are
// retrieved. pageSize is clamped by the API (max 1000).
func (c *Client) Detailed(ctx context.Context, wsID int64, f ReportFilter) ([]DetailedRow, error) {
	url := fmt.Sprintf("%s/workspace/%d/search/time_entries", reportsBase, wsID)
	var all []DetailedRow

	body := f.body()
	body["page_size"] = 1000

	for {
		data, hdr, err := c.reportsRequest(ctx, http.MethodPost, url, body)
		if err != nil {
			return nil, err
		}
		var page []DetailedRow
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("decode detailed report: %w", err)
		}
		all = append(all, page...)

		nextID := hdr.Get("x-next-id")
		nextRow := hdr.Get("x-next-row-number")
		if nextID == "" || nextRow == "" {
			break
		}
		body["first_id"] = atoiOr0(nextID)
		body["first_row_number"] = atoiOr0(nextRow)
		if ts := hdr.Get("x-next-timestamp"); ts != "" {
			body["first_timestamp"] = atoiOr0(ts)
		}
	}
	return all, nil
}

// ExportDetailedPDF asks Toggl to render a native detailed-report PDF and
// returns the raw bytes. This is Toggl's own layout; for invoice-styled output
// use the invoice package instead.
func (c *Client) ExportDetailedPDF(ctx context.Context, wsID int64, f ReportFilter) ([]byte, error) {
	url := fmt.Sprintf("%s/workspace/%d/search/time_entries.pdf", reportsBase, wsID)
	data, _, err := c.reportsRequest(ctx, http.MethodPost, url, f.body())
	return data, err
}

// reportsRequest performs a Reports API request and returns body + headers.
func (c *Client) reportsRequest(ctx context.Context, method, url string, body any) ([]byte, http.Header, error) {
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		reader = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return nil, nil, err
	}
	req.SetBasicAuth(c.token, "api_token")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, &APIError{StatusCode: resp.StatusCode, Method: method, URL: url, Body: string(data)}
	}
	return data, resp.Header, nil
}

func atoiOr0(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}
