package analysis

import (
	"excad/internal/logs"
	"strings"
	"testing"
	"time"
)

func TestAnalysis(t *testing.T) {
	base := time.Date(2026, 12, 1, 23, 59, 59, 0, time.Local)
	rows := []logs.Entry{
		{At: base, IP: "a", Path: "/x", URI: "/x?a", Status: 200, Sent: 15, Received: 4, Duration: time.Millisecond, Raw: "abc."},
		{At: base.Add(time.Second), IP: "a", Path: "/x", URI: "/x?b", Status: 404, Sent: 10, Duration: 3 * time.Millisecond, Raw: "abc?"},
		{At: base.Add(2 * time.Second), IP: "b", Path: "/z", URI: "/z", Status: 503, Sent: 2, Duration: 5 * time.Millisecond, Raw: "def"},
	}
	all := Select(rows, nil)
	s := Summary(all)
	if s.Count != 3 || s.IPs != 2 || s.Sent != 27 || s.Received != 4 || s.Errors != 2 || s.P95 != 5*time.Millisecond || s.Mean != 3*time.Millisecond {
		t.Fatal(s)
	}
	if len(Groups(all, Path)) != 2 || len(Groups(all, URI)) != 3 || len(Groups(all, Day)) != 2 {
		t.Fatal("grouping")
	}
	for _, d := range Dimensions {
		n := 0
		for _, g := range Groups(all, d) {
			hits := Select(rows, []Filter{Equal(d, g.Key)})
			if len(hits) != g.Count {
				t.Errorf("%s %s", d, g.Key)
			}
			n += len(hits)
		}
		if n != 3 {
			t.Errorf("missing rows: %s", d)
		}
	}
	literal, err := Search("ABC.", false)
	if err != nil {
		t.Fatal(err)
	}
	regex, err := Search("^abc", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(Select(rows, []Filter{literal})) != 1 || len(Select(rows, []Filter{regex, Errors, Equal(IP, "a")})) != 1 {
		t.Fatal("search")
	}
	if _, err = Search("[", true); err == nil {
		t.Fatal("invalid regex")
	}
	for input, n := range map[string]int{"2026-12-01": 1, "2026-12-02 00:00": 2, "2026-12-02 ..": 2, "..2026-12-02 00:00:00": 2, "2026-12-01..2026-12-02": 3} {
		f, err := Period(input)
		if err != nil || len(Select(rows, []Filter{f})) != n {
			t.Errorf("%s: %v", input, err)
		}
	}
	for _, input := range []string{"", "..", "2026-12-02..2026-12-01", "2026-02-31"} {
		if _, err = Period(input); err == nil {
			t.Error(input)
		}
	}
}

func TestJSONField(t *testing.T) {
	lines := []string{"{", `  "x": 1,`, `  "a/b~": [`, `    "1",`, `    {`, `      "y": null`, `    }`, `  ]`, `}`}
	entry := logs.Entry{Raw: strings.Join(lines, "")}
	for i := range lines {
		d, ok := JSONField(lines, i)
		want := map[int]string{1: "1", 3: `"1"`, 5: "null"}[i]
		if ok != (want != "") || d.Value(&entry) != want {
			t.Errorf("%d: %s %v", i, d, ok)
		}
		if i == 5 && (d != "JSON /a~1b~0/1/y" || d.Value(&logs.Entry{Raw: "{}"}) != "") {
			t.Fatal(d)
		}
	}
}
