package invoice

import (
	"testing"

	"github.com/thou-arrogant-mortal/claude-skill-toggl/internal/toggl"
)

func i64(v int64) *int64 { return &v }

func sampleRows() []toggl.DetailedRow {
	return []toggl.DetailedRow{
		{
			ProjectID:   i64(1),
			Description: "Backend work",
			RowNumber:   1,
			TimeEntries: []toggl.DetailedRowEntry{{Seconds: 3600, Start: "2026-05-01T09:00:00+00:00"}},
		},
		{
			ProjectID:   i64(1),
			Description: "More backend",
			RowNumber:   2,
			TimeEntries: []toggl.DetailedRowEntry{{Seconds: 1800, Start: "2026-05-01T11:00:00+00:00"}},
		},
		{
			ProjectID:   i64(2),
			Description: "Advisory call",
			RowNumber:   3,
			TimeEntries: []toggl.DetailedRowEntry{{Seconds: 5400, Start: "2026-05-02T13:00:00+00:00"}},
		},
	}
}

func TestBuildItemsGroupings(t *testing.T) {
	names := map[int64]string{1: "Backend", 2: "Advisory"}
	opts := BuildOptions{DefaultRate: 100, ProjectNames: names}

	cases := map[Grouping]int{
		GroupEntry:       3, // one per row
		GroupProject:     2, // Backend, Advisory
		GroupDay:         2, // 2026-05-01, 2026-05-02
		GroupDescription: 3, // three distinct descriptions
	}
	for g, want := range cases {
		o := opts
		o.Grouping = g
		got := len(BuildItems(sampleRows(), o))
		if got != want {
			t.Errorf("grouping %q: got %d items, want %d", g, got, want)
		}
	}
}

func TestBuildItemsProjectAggregation(t *testing.T) {
	names := map[int64]string{1: "Backend", 2: "Advisory"}
	items := BuildItems(sampleRows(), BuildOptions{
		Grouping: GroupProject, DefaultRate: 100, ProjectNames: names,
	})
	byName := map[string]LineItem{}
	for _, li := range items {
		byName[li.Description] = li
	}
	if got := byName["Backend"].Seconds; got != 5400 {
		t.Errorf("Backend seconds: got %d, want 5400", got)
	}
	if got := byName["Backend"].Hours(); got != 1.5 {
		t.Errorf("Backend hours: got %v, want 1.5", got)
	}
}

func TestPerProjectRates(t *testing.T) {
	names := map[int64]string{1: "Backend", 2: "Advisory"}
	items := BuildItems(sampleRows(), BuildOptions{
		Grouping:     GroupProject,
		DefaultRate:  100,
		RatesByName:  map[string]float64{"Advisory": 180},
		ProjectNames: names,
	})
	for _, li := range items {
		switch li.Description {
		case "Backend":
			if li.Rate != 100 {
				t.Errorf("Backend rate: got %v, want 100", li.Rate)
			}
		case "Advisory":
			if li.Rate != 180 {
				t.Errorf("Advisory rate: got %v, want 180", li.Rate)
			}
			if li.Amount() != 1.5*180 {
				t.Errorf("Advisory amount: got %v, want %v", li.Amount(), 1.5*180)
			}
		}
	}
}

func TestTotals(t *testing.T) {
	inv := Invoice{
		TaxPercent: 25.0,
		Items: []LineItem{
			{Description: "a", Seconds: 3600, Rate: 100}, // 100
			{Description: "b", Seconds: 1800, Rate: 100}, // 50
		},
	}
	sub, tax, total := inv.Totals()
	if sub != 150 {
		t.Errorf("subtotal: got %v, want 150", sub)
	}
	if tax != 37.5 {
		t.Errorf("tax: got %v, want 37.5", tax)
	}
	if total != 187.5 {
		t.Errorf("total: got %v, want 187.5", total)
	}
	if inv.TotalSeconds() != 5400 {
		t.Errorf("total seconds: got %d, want 5400", inv.TotalSeconds())
	}
}
