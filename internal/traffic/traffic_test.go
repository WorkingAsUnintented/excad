package traffic

import (
	"excad/internal/logs"
	"os"
	"path/filepath"
	"testing"
)

func TestClassification(t *testing.T) {
	rules, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct{ agent, path, fetch, class string }{
		{"Googlebot", "/", "", "Crawler connu"}, {"GPTBot", "/", "", "Crawler IA"},
		{"Mozilla/5.0 Chrome/94", "/wp-login.php", "navigate", "Scanner suspect"},
		{"Mozilla/5.0 Chrome/94", "/", "navigate", "Humain présumé"},
		{"Mozilla/5.0 Chrome/94", "/", "", "Non identifié"},
		{"", "/healthz", "", "Monitoring"}, {"", "/", "", "Non identifié"},
	} {
		e := logs.Entry{Agent: x.agent, Path: x.path, Fetch: x.fetch, Status: 200, Method: "GET"}
		rules.Classify(&e)
		if e.Class != x.class || e.Reason == "" {
			t.Errorf("%+v => %q", x, e.Class)
		}
	}
}
func TestConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.json")
	put := func(s string) {
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put(`[{"class":"Interne","reason":"VPN","ip":"^192","domain":"^demo$"}]`)
	rules, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	e := logs.Entry{IP: "192.0.2.1"}
	rules.Classify(&e)
	if e.Class == "Interne" {
		t.Fatal("domain ignored")
	}
	e.Domain = "demo"
	rules.Classify(&e)
	if e.Class != "Interne" || e.Reason != "VPN" {
		t.Fatal(e)
	}
	for _, input := range []string{`[{}]`, `[{"ip":"["}]`, `[{"other":"x"}]`, `[] {}`} {
		put(input)
		if _, err = Load(path); err == nil {
			t.Error(input)
		}
	}
}
