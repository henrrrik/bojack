package view

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/henrrrik/bojack/internal/runway"
)

func TestTickRow(t *testing.T) {
	// 10 rows of 12.8 each for 0..128; row 0 is the top.
	for _, c := range []struct {
		v    float64
		want int
	}{{0, 9}, {12.7, 9}, {12.8, 8}, {64, 4}, {70, 4}, {127, 0}, {128, 0}} {
		if got := tickRow(c.v, 128, 10); got != c.want {
			t.Errorf("tickRow(%v) = %d, want %d", c.v, got, c.want)
		}
	}
}

// flatMetric is a metric with a constant value over an hour.
func flatMetric(v, limit float64) runway.StatsMetric {
	start := time.Date(2026, 11, 8, 10, 0, 0, 0, time.Local).UnixMilli()
	var data []runway.StatsPoint
	for i := range 13 {
		data = append(data, runway.StatsPoint{Timestamp: start + int64(i)*5*60*1000, Value: v})
	}
	return runway.StatsMetric{Title: "Memory", Unit: "MiB", Max: limit, Data: data}
}

func chartLines(t *testing.T, m runway.StatsMetric, w, h int) []string {
	t.Helper()
	out := renderChart(testDetailStyles(), m, w, h)
	lines := strings.Split(ansi.Strip(out), "\n")
	if len(lines) != h {
		t.Fatalf("chart has %d lines, want %d:\n%s", len(lines), h, ansi.Strip(out))
	}
	for i, l := range lines {
		if n := ansi.StringWidth(l); n > w {
			t.Errorf("line %d is %d wide, want at most %d: %q", i, n, w, l)
		}
	}
	return lines
}

func rowWithBraille(lines []string) int {
	for i, l := range lines {
		for _, r := range l {
			if r > 0x2800 && r <= 0x28FF {
				return i
			}
		}
	}
	return -1
}

func TestChartValueSitsOnItsTickRow(t *testing.T) {
	// 0..128 MiB in 10 plot rows: ticks 0, 32, 64, 96, 128; 70 is in the
	// row that also holds 64 (64–76.8).
	lines := chartLines(t, flatMetric(70, 128), 60, 12)
	row := rowWithBraille(lines)
	if row < 0 || !strings.HasPrefix(strings.TrimSpace(lines[row]), "64") {
		t.Errorf("the line for 70 should be on the row labelled 64, got row %d:\n%s", row, strings.Join(lines, "\n"))
	}
	if !strings.HasPrefix(strings.TrimSpace(lines[0]), "128") {
		t.Errorf("top row should be labelled with the limit 128:\n%s", strings.Join(lines, "\n"))
	}
	if !strings.HasPrefix(strings.TrimSpace(lines[9]), "0") {
		t.Errorf("bottom plot row should be labelled 0:\n%s", strings.Join(lines, "\n"))
	}
}

func TestChartTimeLabels(t *testing.T) {
	lines := chartLines(t, flatMetric(10, 128), 60, 12)
	last := lines[len(lines)-1]
	if !strings.Contains(last, "10:00") || !strings.Contains(last, "11:00") {
		t.Errorf("time axis should show the start and end, got %q", last)
	}
	if !strings.Contains(lines[len(lines)-2], "└") {
		t.Errorf("second-last line should be the time axis, got %q", lines[len(lines)-2])
	}
}

func TestChartFractionalLimit(t *testing.T) {
	lines := chartLines(t, runway.StatsMetric{Max: 0.5, Data: flatMetric(0.1, 0).Data}, 60, 8)
	if !strings.HasPrefix(strings.TrimSpace(lines[0]), "0.5") {
		t.Errorf("a 0.5 core limit should be labelled 0.5, got:\n%s", strings.Join(lines, "\n"))
	}
}

func TestChartTooSmallOrEmpty(t *testing.T) {
	if renderChart(testDetailStyles(), runway.StatsMetric{}, 60, 12) != "" {
		t.Error("no data should render nothing")
	}
	if renderChart(testDetailStyles(), flatMetric(1, 2), 10, 3) != "" {
		t.Error("a tiny area should render nothing")
	}
}

func TestTimeLabelLayout(t *testing.T) {
	if got := timeLayout(6 * time.Hour); got != "15:04" {
		t.Errorf("6h layout = %q", got)
	}
	if got := timeLayout(7 * 24 * time.Hour); got != "Jan 2" {
		t.Errorf("7d layout = %q", got)
	}
}

// windowed returns m with the interval the stats were requested for, in
// local clock hours on the day flatMetric uses.
func windowed(m runway.StatsMetric, fromHour, toHour int) runway.StatsMetric {
	at := func(h int) int64 { return time.Date(2026, 11, 8, h, 0, 0, 0, time.Local).UnixMilli() }
	m.Interval = runway.StatsInterval{TickMilliseconds: 5 * 60 * 1000, StartTimestamp: at(fromHour), EndTimestamp: at(toHour)}
	return m
}

func TestChartSpansRequestedWindow(t *testing.T) {
	// Data from 10:00 to 11:00, requested for 08:00 to 12:00.
	lines := chartLines(t, windowed(flatMetric(10, 128), 8, 12), 60, 12)
	last := strings.TrimSpace(lines[len(lines)-1])
	if !strings.HasPrefix(last, "08:00") || !strings.HasSuffix(last, "12:00") {
		t.Errorf("time axis should span the requested window 08:00-12:00, got %q", last)
	}
}

func TestChartKeepsPointsOutsideWindow(t *testing.T) {
	// A window inside the data's range must not cut the data off.
	m := flatMetric(10, 128)
	at := func(min int) int64 { return time.Date(2026, 11, 8, 10, min, 0, 0, time.Local).UnixMilli() }
	m.Interval = runway.StatsInterval{StartTimestamp: at(20), EndTimestamp: at(40)}
	lines := chartLines(t, m, 60, 12)
	last := strings.TrimSpace(lines[len(lines)-1])
	if !strings.HasPrefix(last, "10:00") || !strings.HasSuffix(last, "11:00") {
		t.Errorf("time axis should still cover all the data 10:00-11:00, got %q", last)
	}
}

func TestStackedChartsShareRequestedWindow(t *testing.T) {
	late := windowed(flatMetric(0.1, 0.5), 8, 12)
	late.Data = late.Data[6:] // starts at 10:30
	full := windowed(flatMetric(700, 1024), 8, 12)
	out := ansi.Strip(strings.Join(renderCharts(testDetailStyles(), []runway.StatsMetric{late, full}, 80, 10), "\n"))
	if strings.Count(out, "08:00") != 2 || strings.Count(out, "12:00") != 2 {
		t.Errorf("both charts should span the requested window 08:00-12:00:\n%s", out)
	}
}

// minuteMetric has a point per minute of value v from 10:00, for the given
// minutes, and a one-minute tick unless noTick.
func minuteMetric(v float64, minutes []int, noTick bool) runway.StatsMetric {
	start := time.Date(2026, 11, 8, 10, 0, 0, 0, time.Local).UnixMilli()
	m := runway.StatsMetric{Max: 128}
	for _, min := range minutes {
		m.Data = append(m.Data, runway.StatsPoint{Timestamp: start + int64(min)*60*1000, Value: v})
	}
	if !noTick {
		m.Interval.TickMilliseconds = 60 * 1000
	}
	return m
}

func minutes(ranges ...[2]int) []int {
	var out []int
	for _, r := range ranges {
		for i := r[0]; i <= r[1]; i++ {
			out = append(out, i)
		}
	}
	return out
}

// plotRuns returns the lengths of the runs of drawn cells in the plot row
// that holds the line, left to right.
func plotRuns(t *testing.T, m runway.StatsMetric, w, h int) []int {
	t.Helper()
	lines := chartLines(t, m, w, h)
	row := rowWithBraille(lines)
	if row < 0 {
		t.Fatalf("nothing drawn:\n%s", strings.Join(lines, "\n"))
	}
	var runs []int
	n := 0
	for _, r := range lines[row] + " " {
		if r > 0x2800 && r <= 0x28FF {
			n++
		} else if n > 0 {
			runs, n = append(runs, n), 0
		}
	}
	return runs
}

func TestSplitAtGaps(t *testing.T) {
	pts := minuteMetric(1, minutes([2]int{0, 2}, [2]int{4, 4}, [2]int{10, 11}), false).Data
	var got []int
	for _, run := range splitAtGaps(pts, 60*1000) {
		got = append(got, len(run))
	}
	// 2 to 4 is two ticks apart: a gap, as is 4 to 10.
	if want := []int{3, 1, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("run lengths = %v, want %v", got, want)
	}
	if runs := splitAtGaps(pts, 0); len(runs) != 1 || len(runs[0]) != len(pts) {
		t.Errorf("without a tick the points should stay in one run, got %d runs", len(runs))
	}
	if runs := splitAtGaps(nil, 60*1000); len(runs) != 0 {
		t.Errorf("no points should give no runs, got %d", len(runs))
	}
}

func TestChartBreaksLineAtGap(t *testing.T) {
	// A point a minute for two hours, with 40 to 80 missing.
	mins := minutes([2]int{0, 39}, [2]int{81, 120})
	runs := plotRuns(t, minuteMetric(70, mins, false), 64, 12)
	if len(runs) != 2 {
		t.Errorf("the line should be drawn in two parts around the gap, got runs %v", runs)
	}
	if joined := plotRuns(t, minuteMetric(70, mins, true), 64, 12); len(joined) != 1 {
		t.Errorf("without a tick the line should be joined as before, got runs %v", joined)
	}
}

func TestChartDrawsLonePointBetweenGaps(t *testing.T) {
	mins := minutes([2]int{0, 39}, [2]int{60, 60}, [2]int{81, 120})
	if runs := plotRuns(t, minuteMetric(70, mins, false), 64, 12); len(runs) != 3 {
		t.Errorf("a lone point between two gaps should still be drawn, got runs %v", runs)
	}
}

func TestChartKeepsBothSidesOfNarrowGap(t *testing.T) {
	// 14 plot columns for two hours: the gap from 62 to 67 is inside one
	// cell, which must keep the dots of both parts.
	mins := minutes([2]int{0, 62}, [2]int{67, 120})
	split := chartLines(t, minuteMetric(70, mins, false), 18, 12)
	joined := chartLines(t, minuteMetric(70, mins, true), 18, 12)
	if a, b := strings.Join(split, "\n"), strings.Join(joined, "\n"); a != b {
		t.Errorf("a gap too narrow to see should not lose dots:\nsplit:\n%s\njoined:\n%s", a, b)
	}
}
