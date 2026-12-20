package build

import (
	"sort"
	"strings"
	"time"

	"github.com/amiraminb/lume/internal/report/model"
	"github.com/amiraminb/lume/internal/timewarrior"
)

func YearReport(entries []timewarrior.Entry, year int) model.YearReport {
	filtered := filterByYear(entries, year)
	return yearReportFromEntries(filtered, year)
}

func YearReports(entries []timewarrior.Entry) []model.YearReport {
	byYear := make(map[int][]timewarrior.Entry)
	for _, entry := range entries {
		byYear[entry.Start.Year()] = append(byYear[entry.Start.Year()], entry)
	}

	var years []int
	for year := range byYear {
		years = append(years, year)
	}
	sort.Ints(years)

	var reports []model.YearReport
	for _, year := range years {
		reports = append(reports, yearReportFromEntries(byYear[year], year))
	}

	return reports
}

func yearReportFromEntries(entries []timewarrior.Entry, year int) model.YearReport {
	byMonth := groupByMonth(entries)

	var months []model.MonthData
	var yearTotal float64

	for month := time.January; month <= time.December; month++ {
		monthEntries := byMonth[month]
		if len(monthEntries) == 0 {
			continue
		}

		weeks := groupByWeek(monthEntries)
		var monthTotal float64
		for _, w := range weeks {
			monthTotal += w.Total
		}
		yearTotal += monthTotal

		months = append(months, model.MonthData{
			Month:  month,
			Weeks:  weeks,
			ByArea: aggregateByArea(monthEntries),
			Total:  monthTotal,
		})
	}

	return model.YearReport{
		Year:   year,
		Months: months,
		ByArea: aggregateByArea(entries),
		Total:  yearTotal,
	}
}

func WeekReport(entries []timewarrior.Entry, start, end time.Time) model.WeekData {
	var weekEntries []timewarrior.Entry
	for _, e := range entries {
		if !e.Start.Before(start) && e.Start.Before(end) {
			weekEntries = append(weekEntries, e)
		}
	}

	tasks := aggregateByDescription(weekEntries)
	byTag := aggregateByTag(weekEntries)
	byProject := aggregateByProject(weekEntries)

	var total float64
	for _, e := range weekEntries {
		total += e.Duration().Hours()
	}

	return model.WeekData{
		WeekNum:   weekNumber(start),
		Start:     start,
		End:       end.Add(-time.Second),
		Tasks:     tasks,
		ByTag:     byTag,
		ByProject: byProject,
		ByArea:    aggregateByArea(weekEntries),
		Total:     total,
	}
}

func MonthReport(entries []timewarrior.Entry, month time.Month, year int) model.MonthData {
	var monthEntries []timewarrior.Entry
	for _, e := range entries {
		if e.Start.Year() == year && e.Start.Month() == month {
			monthEntries = append(monthEntries, e)
		}
	}

	weeks := groupByWeek(monthEntries)
	var total float64
	for _, w := range weeks {
		total += w.Total
	}

	return model.MonthData{
		Month:  month,
		Weeks:  weeks,
		ByArea: aggregateByArea(monthEntries),
		Total:  total,
	}
}

func DayReport(entries []timewarrior.Entry, date time.Time) model.DayReport {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	end := start.AddDate(0, 0, 1)

	var dayEntries []timewarrior.Entry
	for _, e := range entries {
		if !e.Start.Before(start) && e.Start.Before(end) {
			dayEntries = append(dayEntries, e)
		}
	}

	tasks := aggregateByDescription(dayEntries)
	byTag := aggregateByTag(dayEntries)
	byProject := aggregateByProject(dayEntries)
	var total float64
	for _, e := range dayEntries {
		total += e.Duration().Hours()
	}

	return model.DayReport{
		Date:      start,
		Tasks:     tasks,
		ByTag:     byTag,
		ByProject: byProject,
		ByArea:    aggregateByArea(dayEntries),
		Total:     total,
	}
}

func RangeReport(entries []timewarrior.Entry, start time.Time, end time.Time) model.MonthData {
	var rangeEntries []timewarrior.Entry
	for _, e := range entries {
		if !e.Start.Before(start) && e.Start.Before(end) {
			rangeEntries = append(rangeEntries, e)
		}
	}

	weeks := groupByWeek(rangeEntries)
	var total float64
	for _, w := range weeks {
		total += w.Total
	}

	return model.MonthData{
		Weeks:  weeks,
		ByArea: aggregateByArea(rangeEntries),
		Total:  total,
	}
}

func filterByYear(entries []timewarrior.Entry, year int) []timewarrior.Entry {
	var filtered []timewarrior.Entry
	for _, e := range entries {
		if e.Start.Year() == year {
			filtered = append(filtered, e)
		}
	}
	return filtered
}

func groupByMonth(entries []timewarrior.Entry) map[time.Month][]timewarrior.Entry {
	grouped := make(map[time.Month][]timewarrior.Entry)
	for _, e := range entries {
		month := e.Start.Month()
		grouped[month] = append(grouped[month], e)
	}
	return grouped
}

func groupByWeek(entries []timewarrior.Entry) []model.WeekData {
	weekMap := make(map[time.Time][]timewarrior.Entry)

	for _, e := range entries {
		start := weekStart(e.Start)
		weekMap[start] = append(weekMap[start], e)
	}

	var weeks []model.WeekData
	for weekStartDate, weekEntries := range weekMap {
		weeks = append(weeks, WeekReport(weekEntries, weekStartDate, weekStartDate.AddDate(0, 0, 7)))
	}

	sort.Slice(weeks, func(i, j int) bool {
		return weeks[i].Start.Before(weeks[j].Start)
	})

	return weeks
}

func aggregateByDescription(entries []timewarrior.Entry) []model.TaskSummary {
	type taskKey struct{ project, description, categories string }
	taskMap := make(map[taskKey]*model.TaskSummary)

	for _, e := range entries {
		desc := e.Description
		if desc == "" {
			desc = "(no description)"
		}
		project := projectFromTags(e.Tags)
		// A description reused in two categories must not contribute its
		// combined hours to both task groups. Area is a separate breakdown.
		categories := categoryTags(e.Tags)
		sort.Strings(categories)
		key := taskKey{project, desc, strings.Join(categories, "\x00")}

		if _, exists := taskMap[key]; !exists {
			taskMap[key] = &model.TaskSummary{
				Description: desc,
				Project:     project,
				Tags:        make(map[string]bool),
				DayTotals:   make(map[time.Weekday]float64),
			}
		}
		taskMap[key].TotalTime += e.Duration().Hours()
		taskMap[key].Sessions++
		weekday := e.Start.Weekday()
		taskMap[key].DayTotals[weekday] += e.Duration().Hours()
		for _, tag := range categories {
			taskMap[key].Tags[tag] = true
		}
	}

	var tasks []model.TaskSummary
	for _, t := range taskMap {
		tasks = append(tasks, *t)
	}

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].TotalTime > tasks[j].TotalTime
	})

	return tasks
}

func aggregateByProject(entries []timewarrior.Entry) map[string]float64 {
	projectTime := make(map[string]float64)
	for _, e := range entries {
		project := projectFromTags(e.Tags)
		projectTime[project] += e.Duration().Hours()
	}
	return projectTime
}

func aggregateByArea(entries []timewarrior.Entry) map[string]float64 {
	areas := make(map[string]float64)
	var unassigned float64
	for _, e := range entries {
		area := ""
		for _, tag := range e.Tags {
			if name, ok := strings.CutPrefix(tag, "area:"); ok && name != "" {
				area = name
				break
			}
		}
		if area == "" {
			unassigned += e.Duration().Hours()
		} else {
			areas[area] += e.Duration().Hours()
		}
	}
	// Keep reports without area tags unchanged, even for older databases.
	if len(areas) > 0 && unassigned > 0 {
		areas["unassigned"] += unassigned
	}
	return areas
}

func categoryTags(tags []string) []string {
	var categories []string
	for _, tag := range tags {
		if !strings.HasPrefix(tag, "project:") && !strings.HasPrefix(tag, "area:") {
			categories = append(categories, tag)
		}
	}
	if len(categories) == 0 {
		return []string{"untagged"}
	}
	return categories
}

func aggregateByTag(entries []timewarrior.Entry) map[string]float64 {
	tagTime := make(map[string]float64)
	for _, e := range entries {
		for _, tag := range categoryTags(e.Tags) {
			tagTime[tag] += e.Duration().Hours()
		}
	}
	return tagTime
}

func projectFromTags(tags []string) string {
	for _, tag := range tags {
		if strings.HasPrefix(tag, "project:") {
			name := strings.TrimPrefix(tag, "project:")
			if name != "" {
				return name
			}
		}
	}
	return "unknown"
}

func weekStart(t time.Time) time.Time {
	weekday := int(t.Weekday())
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return start.AddDate(0, 0, -weekday)
}

func weekNumber(start time.Time) int {
	startOfYear := weekStart(time.Date(start.Year(), time.January, 1, 0, 0, 0, 0, start.Location()))
	weeks := int(start.Sub(startOfYear).Hours() / 24 / 7)
	return weeks + 1
}
