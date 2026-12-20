package render

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/amiraminb/lume/internal/report/model"
)

func YearIndex(file *os.File, report model.YearReport) {
	fmt.Fprintf(file, "# Time Report %d\n\n", report.Year)
	fmt.Fprintf(file, "> **Total Tracked:** %s\n\n", formatDuration(report.Total))

	var weeks []model.WeekData
	for _, month := range report.Months {
		weeks = append(weeks, month.Weeks...)
	}
	yearTags, yearProjects := aggregateWeeks(weeks)

	if len(yearProjects) > 0 {
		writeSummary(file, "Project", yearProjects, report.Total)
		fmt.Fprintf(file, "\n")
	}

	if len(yearTags) > 0 {
		writeSummary(file, "Category", yearTags, report.Total)
		fmt.Fprintf(file, "\n")
	}

	fmt.Fprintf(file, "---\n\n")
	fmt.Fprintf(file, "## Months\n\n")

	for _, month := range report.Months {
		monthFile := fmt.Sprintf("%02d-%s.md", month.Month, strings.ToLower(month.Month.String()))
		fmt.Fprintf(file, "- [%s](%s) — %s\n", month.Month.String(), monthFile, formatDuration(month.Total))
	}
}

func MonthFile(file *os.File, month model.MonthData, year int, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "# %s %d\n\n", month.Month.String(), year)
	fmt.Fprintf(file, "> **Monthly Total:** %s\n\n", formatDuration(month.Total))
	fmt.Fprintf(file, "---\n\n")

	monthTags, monthProjects := aggregateWeeks(month.Weeks)

	if len(monthProjects) > 0 {
		writeSummary(file, "Project", monthProjects, month.Total)
		fmt.Fprintf(file, "\n---\n\n")
	}

	if len(monthTags) > 0 {
		writeSummary(file, "Category", monthTags, month.Total)
		fmt.Fprintf(file, "\n---\n\n")
	}

	for _, week := range month.Weeks {
		WeekSection(file, week, birthdayMonth, birthdayDay)
	}
	writeTaskGroups(file, month.TaskGroups)
}

func DayReport(file *os.File, report model.DayReport, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "# Day %d\n", birthdayDayNumber(report.Date, birthdayMonth, birthdayDay))
	fmt.Fprintf(file, "> %s\n\n", report.Date.Format("Monday, Jan 2, 2006"))
	fmt.Fprintf(file, "> **Daily Total:** %s\n\n", formatDuration(report.Total))

	if len(report.ByProject) > 0 {
		writeSummary(file, "Project", report.ByProject, report.Total)
		fmt.Fprintf(file, "\n")
	}

	if len(report.ByTag) > 0 {
		writeSummary(file, "Category", report.ByTag, report.Total)
	}

	if len(report.ByProject) == 0 {
		fmt.Fprintf(file, "No entries found for this day.\n")
		return
	}

	writeTaskGroups(file, report.TaskGroups)
}

func WeekReport(file *os.File, week model.WeekData, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "# Week %d\n", birthdayWeekNumber(week.Start, birthdayMonth, birthdayDay))
	fmt.Fprintf(file, "> %s → %s\n\n",
		week.Start.Format("Mon, Jan 2"),
		week.End.Format("Mon, Jan 2"))

	fmt.Fprintf(file, "**Total:** %s\n\n", formatDuration(week.Total))

	writeWeekdayChart(file, week)
	fmt.Fprintf(file, "\n")

	if len(week.ByProject) > 0 {
		writeShareChart(file, "Projects", week.ByProject, week.Total)
		fmt.Fprintf(file, "\n")
	}

	if len(week.ByTag) > 0 {
		writeShareChart(file, "Categories", week.ByTag, week.Total)
		fmt.Fprintln(file)
	}

	if len(week.ByProject) == 0 {
		fmt.Fprintf(file, "No entries found for this week.\n")
		return
	}

	for _, group := range week.TaskGroups {
		writeCategoryWeekTable(file, group.Title, group.Tasks, weekDays(week))
	}
}

func MonthReport(file *os.File, month model.MonthData, year int, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "# %s %d\n\n", month.Month.String(), year)
	fmt.Fprintf(file, "> **Monthly Total:** %s\n\n", formatDuration(month.Total))
	fmt.Fprintf(file, "---\n\n")

	monthTags, monthProjects := aggregateWeeks(month.Weeks)

	if len(month.Weeks) > 0 {
		writeWeekTrend(file, month.Weeks, birthdayMonth, birthdayDay)
		fmt.Fprintf(file, "\n")
	}

	if len(monthProjects) > 0 {
		writeShareChart(file, "Projects", monthProjects, month.Total)
		fmt.Fprintf(file, "\n---\n\n")
	}

	if len(monthTags) > 0 {
		writeShareChart(file, "Categories", monthTags, month.Total)
		fmt.Fprintf(file, "\n---\n\n")
	}

	if len(month.Weeks) == 0 {
		fmt.Fprintf(file, "No entries found for this month.\n")
		return
	}

	for _, week := range month.Weeks {
		WeekSection(file, week, birthdayMonth, birthdayDay)
	}
	writeTaskGroups(file, month.TaskGroups)
}

func RangeReport(file *os.File, report model.MonthData, start time.Time, end time.Time, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "# %s → %s\n\n", start.Format("Jan 2, 2006"), end.AddDate(0, 0, -1).Format("Jan 2, 2006"))
	fmt.Fprintf(file, "> **Range Total:** %s\n\n", formatDuration(report.Total))
	fmt.Fprintf(file, "---\n\n")

	rangeTags, rangeProjects := aggregateWeeks(report.Weeks)

	if len(report.Weeks) > 0 {
		writeWeekTrend(file, report.Weeks, birthdayMonth, birthdayDay)
		fmt.Fprintf(file, "\n")
	}

	if len(rangeProjects) > 0 {
		writeShareChart(file, "Projects", rangeProjects, report.Total)
		fmt.Fprintf(file, "\n---\n\n")
	}

	if len(rangeTags) > 0 {
		writeShareChart(file, "Categories", rangeTags, report.Total)
		fmt.Fprintf(file, "\n---\n\n")
	}

	if len(report.Weeks) == 0 {
		fmt.Fprintf(file, "No entries found for this range.\n")
		return
	}

	for _, week := range report.Weeks {
		WeekSection(file, week, birthdayMonth, birthdayDay)
	}
	writeTaskGroups(file, report.TaskGroups)
}

func WeekSection(file *os.File, week model.WeekData, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "## Week %d\n", birthdayWeekNumber(week.Start, birthdayMonth, birthdayDay))
	fmt.Fprintf(file, "> %s → %s\n\n",
		week.Start.Format("Mon, Jan 2"),
		week.End.Format("Mon, Jan 2"))

	fmt.Fprintf(file, "**Total:** %s\n\n", formatDuration(week.Total))

	writeWeekdayChart(file, week)
	fmt.Fprintf(file, "\n")

	if len(week.ByProject) > 0 {
		writeShareChart(file, "Projects", week.ByProject, week.Total)
		fmt.Fprintf(file, "\n")
	}

	if len(week.ByTag) > 0 {
		writeShareChart(file, "Categories", week.ByTag, week.Total)
	}

	fmt.Fprintf(file, "---\n\n")
}

func writeWeekTasks(file *os.File, tasks []model.TaskSummary) {
	tasksByTag := groupTasksByTag(tasks)

	var tags []string
	for tag := range tasksByTag {
		tags = append(tags, tag)
	}
	sort.Slice(tags, func(i, j int) bool {
		var totalI, totalJ float64
		for _, groupedTasks := range tasksByTag[tags[i]] {
			totalI += sumTaskHours(groupedTasks)
		}
		for _, groupedTasks := range tasksByTag[tags[j]] {
			totalJ += sumTaskHours(groupedTasks)
		}
		return totalI > totalJ
	})

	for _, tag := range tags {
		projectGroups := tasksByTag[tag]
		var tagTotal float64
		for _, groupedTasks := range projectGroups {
			for _, t := range groupedTasks {
				tagTotal += t.TotalTime
			}
		}

		fmt.Fprintf(file, "### %s\n", tag)
		fmt.Fprintf(file, "**Subtotal:** %s\n\n", formatDuration(tagTotal))

		projects := sortedProjects(projectGroups)
		for _, project := range projects {
			projectTasks := projectGroups[project]
			projectTotal := sumTaskHours(projectTasks)

			fmt.Fprintf(file, "#### project:%s\n", project)
			fmt.Fprintf(file, "**Project Subtotal:** %s\n\n", formatDuration(projectTotal))

			fmt.Fprintf(file, "| Task | Time | Sessions |\n")
			fmt.Fprintf(file, "|:-----|:-----|:---------|\n")

			for _, t := range projectTasks {
				fmt.Fprintf(file, "| %s | %s | %d |\n",
					truncate(t.Description, 55),
					formatDuration(t.TotalTime),
					t.Sessions)
			}
			fmt.Fprintf(file, "\n")
		}
	}
}

func groupTasksByTag(tasks []model.TaskSummary) map[string]map[string][]model.TaskSummary {
	grouped := make(map[string]map[string][]model.TaskSummary)

	for _, t := range tasks {
		tags := taskNonProjectTags(t)
		project := t.Project
		if project == "" {
			project = "unknown"
		}

		for _, tag := range tags {
			if _, ok := grouped[tag]; !ok {
				grouped[tag] = make(map[string][]model.TaskSummary)
			}
			grouped[tag][project] = append(grouped[tag][project], t)
		}
	}

	for tag := range grouped {
		for project := range grouped[tag] {
			sort.Slice(grouped[tag][project], func(i, j int) bool {
				return grouped[tag][project][i].TotalTime > grouped[tag][project][j].TotalTime
			})
		}
	}

	return grouped
}

func taskNonProjectTags(task model.TaskSummary) []string {
	var tags []string
	for tag := range task.Tags {
		if strings.HasPrefix(tag, "project:") || strings.HasPrefix(tag, "area:") {
			continue
		}
		tags = append(tags, tag)
	}
	if len(tags) == 0 {
		return []string{"untagged"}
	}
	sort.Strings(tags)
	return tags
}

func sortedProjects(projectGroups map[string][]model.TaskSummary) []string {
	var projects []string
	for project := range projectGroups {
		projects = append(projects, project)
	}
	sort.Slice(projects, func(i, j int) bool {
		return sumTaskHours(projectGroups[projects[i]]) > sumTaskHours(projectGroups[projects[j]])
	})
	return projects
}

func sumTaskHours(tasks []model.TaskSummary) float64 {
	var total float64
	for _, t := range tasks {
		total += t.TotalTime
	}
	return total
}

func writeTaskGroups(file *os.File, groups []model.TaskGroup) {
	for _, group := range groups {
		writeCategoryTable(file, group.Title, group.Tasks)
	}
}

func writeCategoryTable(file *os.File, title string, tasks []model.TaskSummary) {
	fmt.Fprintf(file, "## %s\n\n", title)

	if len(tasks) == 0 {
		fmt.Fprintf(file, "No entries found.\n\n")
		return
	}

	sorted := sortTasksByProject(tasks)

	fmt.Fprintf(file, "| Project | Task | Work | Personal | Total | Sessions |\n")
	fmt.Fprintf(file, "|:--------|:-----|:-----|:---------|:------|:---------|\n")
	for _, t := range sorted {
		fmt.Fprintf(file, "| %s | %s | %s | %s | %s | %d |\n",
			truncate(projectName(t), 24),
			truncate(t.Description, 55),
			formatDuration(t.ByArea["work"]),
			formatDuration(t.ByArea["personal"]),
			formatDuration(t.TotalTime),
			t.Sessions)
	}
	fmt.Fprintf(file, "\n")
}

func writeCategoryWeekTable(file *os.File, title string, tasks []model.TaskSummary, days []time.Weekday) {
	fmt.Fprintf(file, "## %s\n\n", title)

	if len(tasks) == 0 {
		fmt.Fprintf(file, "No entries found.\n\n")
		return
	}

	sorted := sortTasksByProject(tasks)

	fmt.Fprint(file, "| Project | Task | Work | Personal | Total |")
	for _, day := range days {
		fmt.Fprintf(file, " %s |", day.String()[:3])
	}
	fmt.Fprintf(file, "\n|:--------|:-----|:-----|:---------|:------|%s\n", strings.Repeat(":----|", len(days)))
	for _, t := range sorted {
		fmt.Fprintf(file, "| %s | %s | %s | %s | %s |",
			truncate(projectName(t), 24),
			truncate(t.Description, 55),
			formatDuration(t.ByArea["work"]),
			formatDuration(t.ByArea["personal"]),
			formatDuration(t.TotalTime))
		for _, day := range days {
			fmt.Fprintf(file, " %s |", formatDayHours(t, day))
		}
		fmt.Fprintln(file)
	}
	fmt.Fprintf(file, "\n")
}

func formatDayHours(task model.TaskSummary, day time.Weekday) string {
	hours := task.DayTotals[day]
	if hours <= 0 {
		return ""
	}
	return formatDuration(hours)
}

func projectName(task model.TaskSummary) string {
	if strings.TrimSpace(task.Project) == "" {
		return "unknown"
	}
	return task.Project
}

func sortTasksByProject(tasks []model.TaskSummary) []model.TaskSummary {
	sorted := append([]model.TaskSummary(nil), tasks...)
	sort.Slice(sorted, func(i, j int) bool {
		pi := projectName(sorted[i])
		pj := projectName(sorted[j])
		if pi != pj {
			return pi < pj
		}
		if sorted[i].TotalTime != sorted[j].TotalTime {
			return sorted[i].TotalTime > sorted[j].TotalTime
		}
		return sorted[i].Description < sorted[j].Description
	})
	return sorted
}

func writeSummary(file *os.File, title string, values model.Breakdown, total float64) {
	fmt.Fprintf(file, "| %s | Work | Personal | Total | Share |\n", title)
	fmt.Fprintln(file, "|:---------|:-----|:---------|:------|:------|")
	for _, row := range breakdownRows(values) {
		pct := 0.0
		if total > 0 {
			pct = (row.hours / total) * 100
		}
		fmt.Fprintf(file, "| %s | %s | %s | %s | %.0f%% |\n", strings.ReplaceAll(row.label, "|", "\\|"),
			formatDuration(row.areas["work"]), formatDuration(row.areas["personal"]), formatDuration(row.hours), pct)
	}
	fmt.Fprintf(file, "\n")
}

func formatDuration(hours float64) string {
	// Recover Timewarrior's whole seconds before truncating to minutes.
	// Summed fractional hours can fall just below an exact minute.
	totalMinutes := int(math.Round(hours*3600)) / 60
	h := totalMinutes / 60
	m := totalMinutes % 60

	if h == 0 {
		return fmt.Sprintf("%dm", m)
	}
	if m == 0 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

func truncate(s string, maxLen int) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func birthdayCycleStart(t time.Time, month time.Month, day int) time.Time {
	start := time.Date(t.Year(), month, day, 0, 0, 0, 0, t.Location())
	if t.Before(start) {
		start = time.Date(t.Year()-1, month, day, 0, 0, 0, 0, t.Location())
	}
	return start
}

func birthdayDayNumber(t time.Time, month time.Month, day int) int {
	start := birthdayCycleStart(t, month, day)
	days := int(t.Sub(start).Hours() / 24)
	return days + 1
}

func birthdayWeekNumber(t time.Time, month time.Month, day int) int {
	start := birthdayCycleStart(t, month, day)
	days := int(t.Sub(start).Hours() / 24)
	return (days / 7) + 1
}
