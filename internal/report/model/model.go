package model

import "time"

type TaskSummary struct {
	Description string
	Project     string
	TotalTime   float64
	Sessions    int
	Tags        map[string]bool
	DayTotals   map[time.Weekday]float64
}

type WeekData struct {
	WeekNum   int
	Start     time.Time
	End       time.Time
	Tasks     []TaskSummary
	ByTag     map[string]float64
	ByProject map[string]float64
	ByArea    map[string]float64
	Total     float64
}

type MonthData struct {
	Month  time.Month
	Weeks  []WeekData
	ByArea map[string]float64
	Total  float64
}

type YearReport struct {
	Year   int
	Months []MonthData
	ByArea map[string]float64
	Total  float64
}

type DayReport struct {
	Date      time.Time
	Tasks     []TaskSummary
	ByTag     map[string]float64
	ByProject map[string]float64
	ByArea    map[string]float64
	Total     float64
}
