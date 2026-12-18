package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	a "excad/internal/analysis"
	"excad/internal/logs"

	"github.com/charmbracelet/x/ansi"
)

func fixture() *Model {
	d := new(logs.Data)
	d.Total = 1
	for i := range 50 {
		e := logs.Entry{At: time.Unix(int64(i), 0), URI: fmt.Sprintf("/x?n=%d", i), Path: "/x", IP: fmt.Sprint(i % 2), Method: "GET", Status: 200, Agent: "\x1b[2J中文", Raw: fmt.Sprintf(`{"n":%d,"extra":"ok"}`, i)}
		if i%5 == 0 {
			e.Status = 404
		}
		d.Entries = append(d.Entries, e)
	}
	m := new(Model)
	m.Resize(80, 16)
	m.Ready(d)
	return m
}
func keys(m *Model, seq ...string) {
	for _, key := range seq {
		m.Key(key)
		m.View()
	}
}
func TestNavigation(t *testing.T) {
	m := fixture()
	keys(m, "i", "enter")
	if m.kind != requests || len(m.rows) != 25 || m.rows[1].URI != "/x?n=2" {
		t.Fatal("IP timeline")
	}
	keys(m, "right", "s", "s", "+", "pgdown", "down")
	before := m.selected()
	row, top, w := m.row, m.top, m.columns[m.col].width
	keys(m, "enter", "enter")
	if !strings.Contains(m.View(), `"extra": "ok"`) {
		t.Fatal(m.View())
	}
	keys(m, "esc", "esc")
	if m.selected() != before || m.row != row || m.top != top || m.col != 1 || m.columns[m.col].width != w || !m.desc || m.sort != 1 {
		t.Fatal("lost selection")
	}
	keys(m, "f")
	if m.stats.Count != 20 || len(m.filters) != 2 {
		t.Fatal(m.stats)
	}
	keys(m, "g", "u", "u")
	if m.dim != a.URI || len(m.groups) != 20 {
		t.Fatal("regroup")
	}
	keys(m, "t", "enter")
	if m.stats.Count != 40 || len(m.filters) != 1 {
		t.Fatal("filter removal", m.stats)
	}
	keys(m, "esc")
	if m.stats.Count != 20 || len(m.filters) != 2 {
		t.Fatal("undo")
	}
}
func TestFormsAndColumns(t *testing.T) {
	m := fixture()
	keys(m, "tab", "enter", "c", "text: ", "down", "enter")
	if !m.columns[0].hidden || m.col != 1 {
		t.Fatal(m.columns)
	}
	keys(m, "r", "text:[", "enter")
	if m.notice == nil || m.panel != regex {
		t.Fatal("invalid regex")
	}
	m.Key("ctrl+u")
	m.Paste(`"n":12,`)
	keys(m, "enter")
	if len(m.rows) != 1 || m.rows[0].URI != "/x?n=12" {
		t.Fatal(m.View())
	}
	keys(m, "/", "text:absent", "enter", "j", "enter", "i", "enter", "right", "esc")
	if len(m.rows) != 0 {
		t.Fatal("empty results")
	}
}
func TestResizeAndSafeRendering(t *testing.T) {
	m := fixture()
	for _, key := range []string{"end", "l", "end", "enter", "end", "j", "end", "tab", "end", "esc", "p", "esc", "g", "u", "right", "right", "right", "right", "right"} {
		m.Key(key)
		for _, size := range [][2]int{{120, 30}, {32, 7}, {80, 24}, {5, 4}, {1, 1}} {
			m.Resize(size[0], size[1])
			lines := strings.Split(m.View(), "\n")
			if len(lines) != size[1] {
				t.Fatal(key, size, len(lines))
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > size[0] || strings.Contains(line, "\x1b[2J") {
					t.Fatalf("%v %q", size, line)
				}
			}
			if m.row < m.top || m.row >= m.top+m.bodyHeight() {
				t.Fatal("selection outside view")
			}
		}
	}
	if strings.Contains(fit("\x1b[2Jabc", 12), "\x1b") {
		t.Fatal("unescaped control character")
	}
}

func TestJSONPivot(t *testing.T) {
	m := fixture()
	keys(m, "l", "j", "down", "b")
	if len(m.groups) != 50 || m.dim != "JSON /n" {
		t.Fatal(m.View())
	}
	keys(m, "enter")
	if m.stats.Count != 1 {
		t.Fatal(m.stats)
	}
	keys(m, "esc", "esc", "down", "enter")
	if m.stats.Count != 50 || len(m.filters) != 1 {
		t.Fatal(m.stats)
	}
}
