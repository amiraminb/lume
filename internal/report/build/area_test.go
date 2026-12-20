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
	if week.Total != 6 || !maps.Equal(week.ByArea, areas) || week.ByProject["site"].Total != 6 {
		t.Fatalf("unexpected weekly breakdown: %+v", week)
	}
	if len(week.ByTag) != 2 || week.ByTag["dev"].Total != 3 || week.ByTag["knowledge"].Total != 3 {
		t.Fatalf("categories include metadata: %v", week.ByTag)
	}
	if len(week.TaskGroups) != 0 {
		t.Fatalf("unexpected task details without a category: %+v", week.TaskGroups)
	}
	groups := WeekReport(entries, start, end, "dev", "knowledge").TaskGroups
	if len(groups) != 2 {
		t.Fatalf("expected both requested categories: %+v", groups)
	}
	for _, group := range groups {
		if len(group.Tasks) != 1 || group.Tasks[0].TotalTime != 3 {
			t.Fatalf("reused description counted across categories: %+v", group)
		}
	}
	if got := RangeReport(entries, start, end).ByArea; !maps.Equal(got, areas) {
		t.Fatalf("area totals split across calendar weeks: %v", got)
	}
	if got := DayReport(entries, start.AddDate(0, 0, 1)).ByArea; len(got) != 0 {
		t.Fatalf("unexpected areas for a legacy day: %v", got)
	}
}

func TestDailyAreasForSharedTask(t *testing.T) {
	start := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	entry := func(hour int, area string) timewarrior.Entry {
		at := start.Add(time.Duration(hour) * time.Hour)
		return timewarrior.Entry{
			Start: at, End: at.Add(time.Hour), Description: "Read",
			Tags: []string{"knowledge", "project:books", "area:" + area},
		}
	}
	week := WeekReport([]timewarrior.Entry{
		entry(9, "work"), entry(18, "personal"), entry(33, "work"),
	}, start, start.AddDate(0, 0, 7), "knowledge")

	mon, tue := week.ByDay[time.Monday], week.ByDay[time.Tuesday]
	if mon.Total != 2 || mon.ByArea["work"] != 1 || mon.ByArea["personal"] != 1 {
		t.Fatalf("mixed-area Monday: %+v", mon)
	}
	if tue.Total != 1 || tue.ByArea["work"] != 1 || tue.ByArea["personal"] != 0 {
		t.Fatalf("work-only Tuesday: %+v", tue)
	}
	want := map[string]float64{"work": 2, "personal": 1}
	if len(week.TaskGroups) != 1 || len(week.TaskGroups[0].Tasks) != 1 {
		t.Fatalf("expected one task row: %+v", week.TaskGroups)
	}
	if task := week.TaskGroups[0].Tasks[0]; task.TotalTime != 3 || !maps.Equal(task.ByArea, want) {
		t.Fatalf("shared task should have one split row: %+v", task)
	}
	if !maps.Equal(week.ByProject["books"].ByArea, want) || !maps.Equal(week.ByTag["knowledge"].ByArea, want) {
		t.Fatalf("inconsistent area breakdowns: %+v, %+v", week.ByProject, week.ByTag)
	}
}

func TestRequestedDetailsAcrossWeeks(t *testing.T) {
	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	var entries []timewarrior.Entry
	for i, area := range []string{"work", "personal", "work"} {
		at := start.AddDate(0, 0, 7*i)
		entries = append(entries, timewarrior.Entry{
			Start: at, End: at.Add(time.Hour), Description: "Review",
			Tags: []string{"dev", "misc", "project:site", "area:" + area},
		})
	}
	report := RangeReport(entries, start, start.AddDate(0, 0, 14), "dev")
	if len(report.TaskGroups) != 1 || report.TaskGroups[0].Title != "Dev" || len(report.TaskGroups[0].Tasks) != 1 {
		t.Fatalf("expected only one Dev row across weeks: %+v", report.TaskGroups)
	}
	task := report.TaskGroups[0].Tasks[0]
	if task.TotalTime != 2 || task.Sessions != 2 || task.ByArea["work"] != 1 || task.ByArea["personal"] != 1 {
		t.Fatalf("wrong range or area split: %+v", task)
	}
}
