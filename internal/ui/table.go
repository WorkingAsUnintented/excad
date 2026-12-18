package ui

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	a "excad/internal/analysis"
	"excad/internal/logs"
)

func (m *Model) sortByColumn() {
	if m.col == m.sort {
		m.desc = !m.desc
	} else {
		m.sort = m.col
		m.desc = m.kind == groups && m.col != 0
	}
	m.row = 0
	m.top = 0
	m.order()
}
func (m *Model) order() {
	if m.sort < 0 {
		return
	}
	dir := 1
	if m.desc {
		dir = -1
	}
	switch m.kind {
	case requests:
		d := m.columns[m.sort].dim
		slices.SortStableFunc(m.rows, func(x, y *logs.Entry) int {
			return cmp.Or(dir*d.Compare(x, y), x.At.Compare(y.At))
		})
	case groups:
		slices.SortFunc(m.groups, func(x, y a.Group) int {
			var v int
			switch m.sort {
			case 0:
				if m.dim.IsJSON() {
					v = cmp.Compare(x.Key, y.Key)
				} else if m.dim == a.Day || m.dim == a.Hour || m.dim == a.Minute {
					v = x.First.Compare(y.First)
				} else {
					v = m.dim.Compare(x.Example, y.Example)
				}
			case 1, 2:
				v = cmp.Compare(x.Count, y.Count)
			case 3:
				v = cmp.Compare(x.IPs, y.IPs)
			case 4:
				v = cmp.Compare(x.Errors, y.Errors)
			case 5:
				v = cmp.Compare(percent(x.Errors, x.Count), percent(y.Errors, y.Count))
			case 6:
				v = cmp.Compare(x.Sent, y.Sent)
			case 7:
				v = cmp.Compare(x.Mean, y.Mean)
			case 8:
				v = cmp.Compare(x.P95, y.P95)
			case 9:
				v = cmp.Compare(x.Received, y.Received)
			case 10:
				v = x.First.Compare(y.First)
			case 11:
				v = x.Last.Compare(y.Last)
			}
			return cmp.Or(v*dir, cmp.Compare(x.Key, y.Key))
		})
	case home:
		slices.SortFunc(m.overview, func(x, y a.Overview) int {
			var v int
			switch m.sort {
			case 0:
				v = cmp.Compare(x.Dimension, y.Dimension)
			case 1:
				v = cmp.Compare(x.Distinct, y.Distinct)
			case 2:
				v = cmp.Compare(x.Top, y.Top)
			default:
				v = cmp.Compare(x.Count, y.Count)
			}
			return cmp.Or(v*dir, cmp.Compare(x.Dimension, y.Dimension))
		})
	}
}

func percent(n, total int) float64 { return 100 * float64(n) / float64(max(total, 1)) }
func share(n, total int) string {
	p := percent(n, total)
	units := int(p*0.72 + 0.5)
	if n > 0 {
		units = max(1, units)
	}
	bar := strings.Repeat("█", units/8)
	if rest := units % 8; rest > 0 {
		bar += string([]rune(" ▏▎▍▌▋▊▉")[rest])
	}
	return fmt.Sprintf("%5.1f%% %s", p, bar)
}
func (m *Model) size(n int64) string {
	if n < 1024 {
		return strconv.FormatInt(n, 10) + m.Text(" B", " o")
	}
	v := float64(n)
	for _, unit := range []string{"K", "M", "G", "T", "P", "E"} {
		v /= 1024
		if v < 1024 {
			return fmt.Sprintf("%.1f %s%s", v, unit, m.Text("iB", "io"))
		}
	}
	return ""
}
func duration(d time.Duration) string {
	if d < time.Microsecond {
		return d.String()
	}
	if d < time.Millisecond {
		return d.Round(time.Microsecond).String()
	}
	return d.Round(time.Microsecond * 10).String()
}
func present(s string) string {
	if s == "" {
		return "∅"
	}
	return s
}

func (m *Model) cell(row, col int) string {
	switch m.kind {
	case home:
		if row < 2 {
			if col == 0 {
				return []string{m.Text("All requests", "Toutes les requêtes"), m.label(a.Errors.Label)}[row]
			}
			n := []int{m.stats.Count, m.stats.Errors}[row]
			if col == 3 {
				return strconv.Itoa(n)
			}
			if col == 4 {
				return share(n, m.stats.Count)
			}
			return ""
		}
		x := m.overview[row-2]
		return []string{m.label(string(x.Dimension)), strconv.Itoa(x.Distinct), m.value(x.Dimension, x.Top), strconv.Itoa(x.Count), share(x.Count, m.stats.Count)}[col]
	case groups:
		g := m.groups[row]
		switch col {
		case 0:
			return m.value(m.dim, g.Key)
		case 1:
			return strconv.Itoa(g.Count)
		case 2:
			return share(g.Count, m.stats.Count)
		case 3:
			return strconv.Itoa(g.IPs)
		case 4:
			return strconv.Itoa(g.Errors)
		case 5:
			return fmt.Sprintf("%.1f%%", percent(g.Errors, g.Count))
		case 6:
			return m.size(g.Sent)
		case 7:
			return duration(g.Mean)
		case 8:
			return duration(g.P95)
		case 9:
			return m.size(g.Received)
		case 10:
			return g.First.Format(time.DateTime)
		case 11:
			return g.Last.Format(time.DateTime)
		}
	case requests:
		d := m.columns[col].dim
		return m.value(d, d.Value(m.rows[row]))
	case detail:
		if row == 0 {
			return []string{m.Text("Original JSON", "JSON original"), m.Text("Press Enter to open", "Entrée pour ouvrir")}[col]
		}
		d := a.Dimensions[row-1]
		if col == 0 {
			return m.label(string(d))
		}
		return m.value(d, d.Value(m.entry))
	}
	return ""
}

func (m *Model) visibleCount() int {
	n := 0
	for _, c := range m.columns {
		if !c.hidden {
			n++
		}
	}
	return n
}
func (m *Model) firstVisible() int {
	for i, c := range m.columns {
		if !c.hidden {
			return i
		}
	}
	return 0
}
func (m *Model) changeColumn(right bool) {
	step := -1
	if right {
		step = 1
	}
	for i := m.col + step; i >= 0 && i < len(m.columns); i += step {
		if !m.columns[i].hidden {
			m.col = i
			m.offset = 0
			return
		}
	}
}

// Keep enough room for totals on narrow screens. User resizing takes precedence.
func (m *Model) columnWidth(i int) int {
	c := m.columns[i]
	if c.fixed {
		return c.width
	}
	switch m.kind {
	case home:
		switch i {
		case 0:
			if m.Width < 64 {
				return 16
			}
			return 20
		case 2:
			return min(60, max(8, m.Width-59))
		}
	case groups:
		if i == 0 {
			return min(c.width, max(12, m.Width-30))
		}
	case requests:
		if i == 0 && m.Width < 76 {
			return 19
		}
	case detail:
		if i == 0 {
			return min(c.width, max(10, m.Width/3))
		}
	}
	return c.width
}

func (m *Model) bodyHeight() int { return max(1, m.Height-m.headHeight()-m.footHeight()-1) }
func (m *Model) headHeight() int {
	if m.Height < 7 {
		return 1
	}
	if m.Height < 12 {
		return 3
	}
	return 5
}
func (m *Model) footHeight() int {
	if m.Height < 7 {
		return 1
	}
	if m.Height < 12 {
		return 2
	}
	return 3
}

func follow(pos, top, height int) int { return max(0, min(pos, max(top, pos-height+1))) }
func (m *Model) adjust() {
	if m.data == nil {
		return
	}
	m.row = max(0, min(m.row, m.length()-1))
	h := m.bodyHeight()
	m.top = min(follow(m.row, m.top, h), max(0, m.length()-h))
	m.scroll = min(follow(m.choice, m.scroll, h), max(0, m.panelLength()-h))
	// Keep the active column fully visible, even after a terminal resize.
	m.left = m.col
	if len(m.columns) == 0 {
		return
	}
	remaining := m.Width - 2
	for i := m.col; i >= 0; i-- {
		c := m.columns[i]
		if c.hidden {
			continue
		}
		remaining -= m.columnWidth(i)
		if remaining < 0 {
			break
		}
		m.left = i
		remaining -= 1
	}
}

func (m *Model) pan(right bool) {
	off := &m.offset
	if m.panel != "" {
		off = &m.panelOffset
	}
	limit := width(m.focus())
	if m.kind == rawJSON && m.panel == "" {
		for _, l := range m.lines[m.top:min(len(m.lines), m.top+m.bodyHeight())] {
			limit = max(limit, width(l))
		}
	}
	visible := m.Width - 2
	if m.panel == "" {
		switch m.kind {
		case home, groups, requests:
			visible = min(visible, m.columnWidth(m.col))
		case detail:
			visible -= m.columnWidth(0) + 1
		}
	}
	visible = max(1, visible)
	step := max(1, min(16, visible/2))
	if !right {
		step = -step
	}
	*off = max(0, min(*off+step, limit-visible))
}
