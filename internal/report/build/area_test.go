package build

import (
	"maps"
	"testing"
	"time"

	"github.com/amiraminb/lume/internal/timewarrior"
)

func TestAreaBreakdown(t *testing.T) {
	// Timewarrior's Monday–Sunday range includes the last Sunday, even
	// though Lume groups calendar months into Sunday–Saturday weeks.
	start := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 7)
	entry := func(day, hours int, tags ...string) timewarrior.Entry {
		at := start.AddDate(0, 0, day)
		return timewarrior.Entry{
			Start: at, End: at.Add(time.Duration(hours) * time.Hour),
			Description: "Review", Tags: append(tags, "project:site"),
		}
	}
	entries := []timewarrior.Entry{
		entry(0, 2, "dev", "area:work"),
		entry(1, 1, "dev"),
		entry(6, 3, "area:personal", "knowledge"),
		entry(7, 4, "area:work", "meetings"),
	}
	week := WeekReport(entries, start, end)
	areas := map[string]float64{"work": 2, "personal": 3, "unassigned": 1}
	if week.Total != 6 || !maps.Equal(week.ByArea, areas) || week.ByProject["site"] != 6 {
		t.Fatalf("unexpected weekly breakdown: %+v", week)
	}
	if !maps.Equal(week.ByTag, map[string]float64{"dev": 3, "knowledge": 3}) {
		t.Fatalf("categories include metadata: %v", week.ByTag)
	}
	if len(week.Tasks) != 2 || week.Tasks[0].TotalTime != 3 || week.Tasks[1].TotalTime != 3 {
		t.Fatalf("reused description counted across categories: %+v", week.Tasks)
	}
	if got := RangeReport(entries, start, end).ByArea; !maps.Equal(got, areas) {
		t.Fatalf("area totals split across calendar weeks: %v", got)
	}
	if got := DayReport(entries, start.AddDate(0, 0, 1)).ByArea; len(got) != 0 {
		t.Fatalf("unexpected areas for a legacy day: %v", got)
	}
}
