package main

import "testing"

func TestParseDuration(t *testing.T) {
	cases := map[string]int64{
		"1h30m": 5400,
		"45m":   2700,
		"90s":   90,
		"3600":  3600,
		"":      0,
	}
	for in, want := range cases {
		got, err := parseDuration(in)
		if err != nil {
			t.Fatalf("parseDuration(%q) error: %v", in, err)
		}
		if got != want {
			t.Errorf("parseDuration(%q) = %d, want %d", in, got, want)
		}
	}
	if _, err := parseDuration("nonsense"); err == nil {
		t.Error("parseDuration(\"nonsense\") should error")
	}
}

func TestParseTime(t *testing.T) {
	// Empty stays empty.
	if got, _ := parseTime(""); got != "" {
		t.Errorf("parseTime(\"\") = %q, want empty", got)
	}
	// RFC3339 passes through (already includes a zone).
	if got, err := parseTime("2026-06-02T09:00:00+03:00"); err != nil || got != "2026-06-02T09:00:00+03:00" {
		t.Errorf("parseTime RFC3339 = %q, err %v", got, err)
	}
	// A local date/time parses without error and yields RFC3339.
	if got, err := parseTime("2026-06-02 09:00"); err != nil || got == "" {
		t.Errorf("parseTime local = %q, err %v", got, err)
	}
	if _, err := parseTime("not-a-time"); err == nil {
		t.Error("parseTime(\"not-a-time\") should error")
	}
}

func TestSplitCSV(t *testing.T) {
	got := splitCSV(" a, b ,,c ")
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("splitCSV len = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("splitCSV[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if splitCSV("   ") != nil {
		t.Error("splitCSV of blanks should be nil")
	}
}
