package main

import (
	"context"
	"fmt"
	"os"

	"github.com/thou-arrogant-mortal/claude-skill-toggl/internal/toggl"
)

// reportFlags registers the filter flags shared by report commands.
type reportFlags struct {
	start    *string
	end      *string
	project  *string
	client   *string
	tags     *string
	billable *bool
}

func registerReportFlags(fs interface {
	String(string, string, string) *string
	Bool(string, bool, string) *bool
}) *reportFlags {
	return &reportFlags{
		start:    fs.String("start", firstOfMonth(), "start date YYYY-MM-DD"),
		end:      fs.String("end", today(), "end date YYYY-MM-DD"),
		project:  fs.String("project", "", "filter by project name(s) or ID(s), comma-separated"),
		client:   fs.String("client", "", "filter by client name(s) or ID(s), comma-separated"),
		tags:     fs.String("tags", "", "filter by tag name(s) or ID(s), comma-separated"),
		billable: fs.Bool("billable", false, "only billable entries"),
	}
}

// build resolves the filter refs into IDs.
func (rf *reportFlags) build(ctx context.Context, c *toggl.Client, wsID int64, seen map[string]bool) (toggl.ReportFilter, error) {
	f := toggl.ReportFilter{StartDate: *rf.start, EndDate: *rf.end}
	for _, ref := range splitCSV(*rf.project) {
		id, err := c.ResolveProjectID(ctx, wsID, ref)
		if err != nil {
			return f, err
		}
		f.ProjectIDs = append(f.ProjectIDs, id)
	}
	for _, ref := range splitCSV(*rf.client) {
		id, err := c.ResolveClientID(ctx, wsID, ref)
		if err != nil {
			return f, err
		}
		f.ClientIDs = append(f.ClientIDs, id)
	}
	if names := splitCSV(*rf.tags); len(names) > 0 {
		tags, err := c.Tags(ctx, wsID)
		if err != nil {
			return f, err
		}
		byName := map[string]int64{}
		for _, t := range tags {
			byName[t.Name] = t.ID
		}
		for _, ref := range names {
			if id, ok := byName[ref]; ok {
				f.TagIDs = append(f.TagIDs, id)
			} else {
				var id int64
				if _, e := fmt.Sscan(ref, &id); e == nil {
					f.TagIDs = append(f.TagIDs, id)
				} else {
					return f, fmt.Errorf("unknown tag %q", ref)
				}
			}
		}
	}
	if seen["billable"] {
		f.Billable = rf.billable
	}
	return f, nil
}

func projectNameMap(ctx context.Context, c *toggl.Client, wsID int64) (map[int64]string, error) {
	projects, err := c.Projects(ctx, wsID, toggl.ProjectFilter{})
	if err != nil {
		return nil, err
	}
	m := map[int64]string{}
	for _, p := range projects {
		m[p.ID] = p.Name
	}
	return m, nil
}

func cmdReportSummary(ctx context.Context, args []string) error {
	fs, ws := flagSet("report summary")
	rf := registerReportFlags(fs)
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	seen := setFlags(fs)
	f, err := rf.build(ctx, c, wsID, seen)
	if err != nil {
		return err
	}
	rep, err := c.Summary(ctx, wsID, f)
	if err != nil {
		return err
	}
	names, err := projectNameMap(ctx, c, wsID)
	if err != nil {
		return err
	}

	type projLine struct {
		ProjectID   *int64  `json:"project_id"`
		ProjectName string  `json:"project_name"`
		Seconds     int64   `json:"seconds"`
		Hours       float64 `json:"hours"`
	}
	var lines []projLine
	var total int64
	for _, g := range rep.Groups {
		var secs int64
		for _, sg := range g.SubGroups {
			secs += sg.Seconds
		}
		total += secs
		name := "(no project)"
		if g.ID != nil {
			if n, ok := names[*g.ID]; ok {
				name = n
			} else {
				name = fmt.Sprintf("project %d", *g.ID)
			}
		}
		lines = append(lines, projLine{ProjectID: g.ID, ProjectName: name, Seconds: secs, Hours: round2(float64(secs) / 3600)})
	}
	return printJSON(map[string]any{
		"start_date":    f.StartDate,
		"end_date":      f.EndDate,
		"total_seconds": total,
		"total_hours":   round2(float64(total) / 3600),
		"projects":      lines,
	})
}

func cmdReportDetailed(ctx context.Context, args []string) error {
	fs, ws := flagSet("report detailed")
	rf := registerReportFlags(fs)
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	seen := setFlags(fs)
	f, err := rf.build(ctx, c, wsID, seen)
	if err != nil {
		return err
	}
	rows, err := c.Detailed(ctx, wsID, f)
	if err != nil {
		return err
	}
	names, err := projectNameMap(ctx, c, wsID)
	if err != nil {
		return err
	}

	type line struct {
		Description string  `json:"description"`
		ProjectName string  `json:"project_name"`
		ProjectID   *int64  `json:"project_id"`
		Seconds     int64   `json:"seconds"`
		Hours       float64 `json:"hours"`
		Billable    bool    `json:"billable"`
		Start       string  `json:"start"`
		Stop        string  `json:"stop"`
	}
	var out []line
	var total int64
	for _, r := range rows {
		secs := r.Seconds()
		total += secs
		pn := "(no project)"
		if r.ProjectID != nil {
			if n, ok := names[*r.ProjectID]; ok {
				pn = n
			}
		}
		var start, stop string
		if len(r.TimeEntries) > 0 {
			start = r.TimeEntries[0].Start
			stop = r.TimeEntries[len(r.TimeEntries)-1].Stop
		}
		out = append(out, line{
			Description: r.Description, ProjectName: pn, ProjectID: r.ProjectID,
			Seconds: secs, Hours: round2(float64(secs) / 3600), Billable: r.Billable,
			Start: start, Stop: stop,
		})
	}
	return printJSON(map[string]any{
		"start_date":    f.StartDate,
		"end_date":      f.EndDate,
		"count":         len(out),
		"total_seconds": total,
		"total_hours":   round2(float64(total) / 3600),
		"entries":       out,
	})
}

func cmdReportPDF(ctx context.Context, args []string) error {
	fs, ws := flagSet("report pdf")
	rf := registerReportFlags(fs)
	out := fs.String("out", "toggl-report.pdf", "output PDF path")
	c, wsID, err := setup(ctx, fs, ws, args)
	if err != nil {
		return err
	}
	seen := setFlags(fs)
	f, err := rf.build(ctx, c, wsID, seen)
	if err != nil {
		return err
	}
	data, err := c.ExportDetailedPDF(ctx, wsID, f)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	return printJSON(map[string]any{"file": *out, "bytes": len(data)})
}

func round2(f float64) float64 {
	return float64(int64(f*100+0.5)) / 100
}
