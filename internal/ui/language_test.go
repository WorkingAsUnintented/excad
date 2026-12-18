package ui

import (
	"compress/gzip"
	"slices"
	"strings"
	"testing"

	a "excad/internal/analysis"
	"excad/internal/i18n"
	"excad/internal/logs"
	"excad/internal/traffic"
)

func expectText(t *testing.T, m *Model, parts ...string) {
	t.Helper()
	view := m.View()
	for _, s := range parts {
		if !strings.Contains(view, s) {
			t.Fatalf("missing %q in\n%s", s, view)
		}
	}
}

func TestSwitchFromMenu(t *testing.T) {
	m := fixture()
	expectText(t, m, "Home", "All requests", "50 requests", "Filters")
	m.Key("tab")
	expectText(t, m, "F2", "Switch to French")
	for i, action := range m.actions() {
		if action.key == "f2" {
			m.choice = i
			m.Key("enter")
			break
		}
	}
	if m.panel != "" || m.Language != i18n.French {
		t.Fatal(m.View())
	}
	expectText(t, m, "Accueil", "Toutes les requêtes", "50 requêtes", "Filtres")
	m.Key("tab")
	expectText(t, m, "Passer en anglais")
	m.Key("f2")
	expectText(t, m, "Switch to French")
	keys(m, "esc", "enter")
	expectText(t, m, "Home › Requests", "Timestamp", "Method")
}

func TestSwitchPreservesExploration(t *testing.T) {
	m := fixture()
	keys(m, "i", "enter", "right", "s", "s", "+", "pgdown", "down")
	selected := m.selected()
	rows := slices.Clone(m.rows)
	columns := slices.Clone(m.columns)
	row, top, col, n := m.row, m.top, m.col, len(m.stack)
	stats := m.stats
	before := m.View()
	m.Key("f2")
	expectText(t, m, "Accueil › IP client › Requêtes", "IP client=0", "Filtres [1]")
	if m.selected() != selected || m.row != row || m.top != top || m.col != col || m.sort != 1 || !m.desc || len(m.stack) != n || !slices.Equal(m.columns, columns) || !slices.Equal(m.rows, rows) || m.stats != stats {
		t.Fatal("switch changed navigation, sorting or matching requests")
	}
	keys(m, "enter", "j", "down")
	lines := slices.Clone(m.lines)
	m.Key("f2")
	if m.row != 1 || !slices.Equal(m.lines, lines) {
		t.Fatal("JSON view changed")
	}
	expectText(t, m, "Original JSON", "Details › JSON")
	keys(m, "esc", "esc")
	if m.View() != before {
		t.Fatal("history did not restore the original view")
	}
}

func TestTranslatedGroupsUseOriginalKeys(t *testing.T) {
	m := fixture()
	for i := range m.data.Entries {
		e := &m.data.Entries[i]
		e.Class = "Humain présumé"
		if i%2 == 0 {
			e.Class = "Crawler IA"
		}
	}
	m.groupBy(a.Class)
	expectText(t, m, "AI crawler", "Likely human")
	keys(m, "enter", "f2")
	expectText(t, m, "Trafic=Crawler IA")
	if m.stats.Count != 25 || m.selected().Class != "Crawler IA" {
		t.Fatal(m.stats)
	}
	keys(m, "g", "f2", "t")
	expectText(t, m, "Active filters", "Traffic=AI crawler")
	keys(m, "enter")
	if m.stats.Count != 50 {
		t.Fatal(m.stats)
	}
	m.CustomLabels = map[string]bool{"Crawler IA": true}
	m.groupBy(a.Class)
	expectText(t, m, "Crawler IA")
}

func TestLanguageDoesNotTranslateInput(t *testing.T) {
	m := fixture()
	keys(m, "/", "text:Jour=Trafic", "f2")
	expectText(t, m, "Recherche texte", "Jour=Trafic")
	keys(m, "enter", "f2", "t")
	expectText(t, m, "Text=Jour=Trafic")
	keys(m, "esc", "p", "text:2025-02-31", "enter")
	expectText(t, m, "invalid date")
	m.Key("f2")
	expectText(t, m, "date invalide", "2025-02-31")
	keys(m, "esc", "r", "text:[", "enter")
	expectText(t, m, "crochet ] manquant")
	m.Key("f2")
	expectText(t, m, "missing closing ]")
	for _, d := range []a.Dimension{a.Agent, a.URI, a.Referer, a.Host, a.File, a.Domain, "JSON /name"} {
		if m.value(d, "Trafic") != "Trafic" {
			t.Error(d)
		}
	}
}

func TestBuiltInRuleTranslations(t *testing.T) {
	rules, err := traffic.Load("")
	if err != nil {
		t.Fatal(err)
	}
	m := new(Model)
	for _, rule := range rules {
		if rule.Class != "Monitoring" && m.value(a.Class, rule.Class) == rule.Class {
			t.Error(rule.Class)
		}
		if m.value(a.Reason, rule.Reason) == rule.Reason {
			t.Error(rule.Reason)
		}
	}
}

func TestFileReportLanguage(t *testing.T) {
	m := new(Model)
	m.Resize(110, 24)
	m.Ready(&logs.Data{Progress: logs.Progress{Total: 1, Invalid: 1, Issues: []logs.FileIssue{{File: "Jour.gz", Err: gzip.ErrHeader}}}})
	expectText(t, m, "File report", "1 invalid line", "Jour.gz · gzip: invalid header")
	m.Key("f2")
	expectText(t, m, "Lecture des fichiers", "1 ligne invalide", "Jour.gz · en-tête gzip invalide")
}
