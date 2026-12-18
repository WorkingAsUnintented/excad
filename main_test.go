package main

import (
	"errors"
	"flag"
	"io"
	"strings"
	"testing"

	"excad/internal/i18n"
	"excad/internal/logs"
	"excad/internal/traffic"

	tea "charm.land/bubbletea/v2"
)

func TestBubbleTea(t *testing.T) {
	m := new(app)
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 20})
	m.Update(update{data: &logs.Data{Entries: []logs.Entry{{Raw: `{"message":"value"}`}}}})
	for range 3 {
		m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	}
	if v := m.View(); !v.AltScreen || !strings.Contains(v.Content, "Original JSON") {
		t.Fatal(v.Content)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	m.Update(tea.PasteMsg{Content: "needle"})
	if !strings.Contains(m.View().Content, "needle") {
		t.Fatal("paste")
	}
}

func TestExampleLog(t *testing.T) {
	rules, err := traffic.Load("")
	if err != nil {
		t.Fatal(err)
	}
	files, err := logs.Discover("testdata/example.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	m := &app{updates: load(files, rules)}
	m.Resize(100, 24)
	for cmd := m.Init(); cmd != nil; {
		_, cmd = m.Update(cmd())
	}
	if m.Progress.Valid != 6 || m.Progress.Invalid != 0 || len(m.Progress.Issues) > 0 {
		t.Fatal(m.Progress)
	}
	if !strings.Contains(m.View().Content, "3 IP") {
		t.Fatal("IP count")
	}
	m.Key("e")
	if !strings.Contains(m.View().Content, "3 requests") {
		t.Fatal("error count")
	}
	m.Key("u")
	m.Key("enter")
	if view := m.View().Content; !strings.Contains(view, "2 requests") || !strings.Contains(view, "/search") {
		t.Fatal(view)
	}
	m.Key("i")
	for range 2 {
		m.Key("t")
		m.Key("enter")
	}
	if view := m.View().Content; !strings.Contains(view, "4 requests") || !strings.Contains(view, "1 IP") {
		t.Fatal(view)
	}
}

func TestLanguageOptions(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want options
	}{
		{nil, options{lang: i18n.English, path: "."}},
		{[]string{"--lang", "fr", "--rules", "local.json", "sample.log"}, options{lang: i18n.French, path: "sample.log", rules: "local.json"}},
		{[]string{"--lang=en", "logs"}, options{lang: i18n.English, path: "logs"}},
	} {
		got, err := parseOptions(tc.args, io.Discard)
		if err != nil || got != tc.want {
			t.Errorf("%v: got %+v, %v", tc.args, got, err)
		}
	}
	for _, args := range [][]string{{"--lang", "de"}, {"--lang"}, {"--lang="}} {
		if _, err := parseOptions(args, io.Discard); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	for lang, expected := range map[string]string{"en": "Interface language", "fr": "Langue de l’interface"} {
		var help strings.Builder
		_, err := parseOptions([]string{"--lang", lang, "-h"}, &help)
		if !errors.Is(err, flag.ErrHelp) || !strings.Contains(help.String(), expected) {
			t.Fatal(lang, err, help.String())
		}
	}
}

func TestLanguageKeyWhileLoading(t *testing.T) {
	m := new(app)
	m.Resize(100, 24)
	if !strings.Contains(m.View().Content, "Loading") {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	if !strings.Contains(m.View().Content, "Lecture en cours") {
		t.Fatal(m.View())
	}
	m.Update(update{data: new(logs.Data)})
	if !strings.Contains(m.View().Content, "Accueil") {
		t.Fatal(m.View())
	}
}
