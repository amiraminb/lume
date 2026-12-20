package render

import (
	"fmt"
	"os"
	"time"

	"github.com/amiraminb/lume/internal/report/model"
)

// CompactDayReport renders the useful totals and task breakdown without charts
// or bordered tables.
func CompactDayReport(file *os.File, report model.DayReport, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "%s %s %s %s\n",
		titleStyle.Render(fmt.Sprintf("Day %d", birthdayDayNumber(report.Date, birthdayMonth, birthdayDay))),
		subtleStyle.Render("·"),
		dateStyle.Render(report.Date.Format("Mon, Jan 2")),
		totalStyle.Render(formatDuration(report.Total)))

	if report.Total > 0 {
		writeCompactRows(file, "Day", []chartRow{
			{report.Date.Format("Mon"), report.ByArea, report.Total},
		}, 0)
	}
	writeCompactBreakdowns(file, report.ByProject, report.ByTag, report.Total)
	writeCompactTaskGroups(file, report.TaskGroups)

	if len(report.ByProject) == 0 {
		fmt.Fprintln(file, emptyStyle.Render("No entries found."))
	}
}

// CompactWeekReport renders daily, project, category, and task totals as
// compact lines instead of charts and tables.
func CompactWeekReport(file *os.File, week model.WeekData, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "%s %s %s %s\n",
		titleStyle.Render(fmt.Sprintf("Week %d", birthdayWeekNumber(week.Start, birthdayMonth, birthdayDay))),
		subtleStyle.Render("·"),
		dateStyle.Render(weekDateRange(week.Start, week.End)),
		totalStyle.Render(formatDuration(week.Total)))

	writeCompactDailyTotals(file, week)
	writeCompactBreakdowns(file, week.ByProject, week.ByTag, week.Total)
	writeCompactTaskGroups(file, week.TaskGroups)

	if len(week.ByProject) == 0 {
		fmt.Fprintln(file, emptyStyle.Render("No entries found."))
	}
}

// CompactMonthReport renders a month as a one-line summary followed by weekly
// totals and aggregate breakdowns.
func CompactMonthReport(file *os.File, month model.MonthData, year int, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "%s %s\n",
		titleStyle.Render(fmt.Sprintf("%s %d", month.Month.String(), year)),
		totalStyle.Render(formatDuration(month.Total)))

	writeCompactWeekTotals(file, month.Weeks, birthdayMonth, birthdayDay)
	tags, projects := aggregateWeeks(month.Weeks)
	writeCompactBreakdowns(file, projects, tags, month.Total)
	writeCompactTaskGroups(file, month.TaskGroups)

	if len(month.Weeks) == 0 {
		fmt.Fprintln(file, emptyStyle.Render("No entries found."))
	}
}

// CompactRangeReport renders a custom range without the weekly matrix.
func CompactRangeReport(file *os.File, report model.MonthData, start, end time.Time, birthdayMonth time.Month, birthdayDay int) {
	fmt.Fprintf(file, "%s %s\n",
		dateStyle.Render(fmt.Sprintf("%s → %s", start.Format("Jan 2, 2006"), end.AddDate(0, 0, -1).Format("Jan 2, 2006"))),
		totalStyle.Render(formatDuration(report.Total)))

	writeCompactWeekTotals(file, report.Weeks, birthdayMonth, birthdayDay)
	tags, projects := aggregateWeeks(report.Weeks)
	writeCompactBreakdowns(file, projects, tags, report.Total)
	writeCompactTaskGroups(file, report.TaskGroups)

	if len(report.Weeks) == 0 {
		fmt.Fprintln(file, emptyStyle.Render("No entries found."))
	}
}

func writeCompactBreakdowns(file *os.File, projects, tags model.Breakdown, total float64) {
	writeCompactRows(file, "Projects", breakdownRows(projects), total)
	writeCompactRows(file, "Categories", breakdownRows(tags), total)
}

func writeCompactRows(file *os.File, title string, values []chartRow, shareOf float64) {
	if len(values) == 0 {
		return
	}

	rows := [][4]string{{title + ":", "Work", "Personal", "Total"}}
	for _, value := range values {
		rows = append(rows, [4]string{
			"  " + value.label,
			formatDuration(value.areas["work"]),
			formatDuration(value.areas["personal"]),
			formatDuration(value.hours),
		})
	}

	// Pad the plain text before styling so ANSI escapes don't affect alignment.
	var widths [4]int
	for _, row := range rows {
		for i, value := range row {
			widths[i] = max(widths[i], len([]rune(value)))
		}
	}
	for i, row := range rows {
		label := fmt.Sprintf("%-*s", widths[0], row[0])
		work := fmt.Sprintf("%-*s", widths[1], row[1])
		personal := fmt.Sprintf("%-*s", widths[2], row[2])
		total := row[3]
		if i == 0 {
			fmt.Fprintln(file, headerStyle.Render(label+"  "+work+"  "+personal+"  "+total))
			continue
		}
		if shareOf > 0 {
			total = fmt.Sprintf("%-*s", widths[3], total)
		}
		fmt.Fprintf(file, "%s  %s  %s  %s", dateStyle.Render(label),
			areaStyle.Render(work), areaStyle.Render(personal), totalStyle.Render(total))
		if shareOf > 0 {
			fmt.Fprint(file, shareStyle.Render(fmt.Sprintf("  (%3.0f%%)", values[i-1].hours/shareOf*100)))
		}
		fmt.Fprintln(file)
	}
}

func writeCompactDailyTotals(file *os.File, week model.WeekData) {
	var periods []chartRow
	for _, day := range weekDays(week) {
		if totals := week.ByDay[day]; totals.Total > 0 {
			periods = append(periods, chartRow{day.String()[:3], totals.ByArea, totals.Total})
		}
	}
	writeCompactRows(file, "Days", periods, 0)
}

func writeCompactWeekTotals(file *os.File, weeks []model.WeekData, birthdayMonth time.Month, birthdayDay int) {
	var periods []chartRow
	for _, week := range weeks {
		label := fmt.Sprintf("W%-2d %s", birthdayWeekNumber(week.Start, birthdayMonth, birthdayDay),
			weekDateRange(week.Start, week.End))
		periods = append(periods, chartRow{label, week.ByArea, week.Total})
	}
	writeCompactRows(file, "Weeks", periods, 0)
}

func writeCompactTaskGroups(file *os.File, groups []model.TaskGroup) {
	for _, group := range groups {
		projectWidth := 0
		for _, task := range group.Tasks {
			projectWidth = max(projectWidth, len([]rune(projectName(task))))
		}
		rows := make([]chartRow, 0, len(group.Tasks))
		for _, task := range sortTasksByProject(group.Tasks) {
			label := fmt.Sprintf("%-*s  %s", projectWidth, projectName(task), truncate(task.Description, 72))
			rows = append(rows, chartRow{label, task.ByArea, task.TotalTime})
		}
		writeCompactRows(file, group.Title, rows, 0)
	}
}
