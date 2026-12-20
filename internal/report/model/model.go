package model

import "time"

type TaskSummary struct {
	Description string
	Project     string
	TotalTime   float64
	ByArea      map[string]float64
	Sessions    int
	Tags        map[string]bool
	DayTotals   map[time.Weekday]float64
}

type TaskGroup struct {
	Title string
	Tasks []TaskSummary
}

type Totals struct {
	ByArea map[string]float64
	Total  float64
}

func (t *Totals) Add(area string, hours float64) {
	if t.ByArea == nil {
		t.ByArea = make(map[string]float64)
	}
	t.ByArea[area] += hours
	t.Total += hours
}

// Breakdown groups hours by project or category, retaining the area split.
type Breakdown map[string]Totals

func (b Breakdown) Add(label, area string, hours float64) {
	t := b[label]
	t.Add(area, hours)
	b[label] = t
}

func (b Breakdown) Merge(other Breakdown) {
	for label, totals := range other {
		for area, hours := range totals.ByArea {
			b.Add(label, area, hours)
		}
	}
}

type WeekData struct {
	WeekNum    int
	Start      time.Time
	End        time.Time
	TaskGroups []TaskGroup
	ByDay      map[time.Weekday]Totals
	ByTag      Breakdown
	ByProject  Breakdown
	ByArea     map[string]float64
	Total      float64
}

type MonthData struct {
	Month      time.Month
	Weeks      []WeekData
	TaskGroups []TaskGroup
	ByArea     map[string]float64
	Total      float64
}

type YearReport struct {
	Year   int
	Months []MonthData
	ByArea map[string]float64
	Total  float64
}

type DayReport struct {
	Date       time.Time
	TaskGroups []TaskGroup
	ByTag      Breakdown
	ByProject  Breakdown
	ByArea     map[string]float64
	Total      float64
}
