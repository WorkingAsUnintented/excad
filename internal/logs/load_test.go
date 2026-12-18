package logs

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sample = `{"ts":2.5,"request":{"method":"POST","uri":"/a?b=1","host":"EXAMPLE.org:443","client_ip":"192.0.2.1","remote_ip":"127.0.0.1","headers":{"user-agent":["Probe"],"Referer":["https://example.org"]}},"status":404,"bytes_read":40,"size":128,"duration":0.012,"resp_headers":{"Content-Type":["text/plain; charset=utf-8"]}}`

func TestCaddy(t *testing.T) {
	e, err := Caddy(sample)
	if err != nil || e.Raw != sample || !e.At.Equal(time.Unix(2, 500000000)) || e.IP != "192.0.2.1" || e.Domain != "example.org" || e.Host != "EXAMPLE.org:443" || e.Path != "/a" || e.URI != "/a?b=1" || e.Agent != "Probe" || e.ContentType != "text/plain" || e.Duration != 12*time.Millisecond || e.Sent != 128 || e.Received != 40 {
		t.Fatalf("%+v %v", e, err)
	}
	e, err = Caddy(strings.Replace(sample, "192.0.2.1", "", 1))
	if err != nil || e.IP != "127.0.0.1" {
		t.Fatal("missing IP fallback")
	}
	for _, bad := range []string{"", "[]", "{}", `{"ts":123,"request":{"uri":"/","method":"GET"}}`, `{"status":200}`, strings.Replace(sample, "0.012", "-1", 1)} {
		if _, err := Caddy(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
func TestMixedDirectory(t *testing.T) {
	root := t.TempDir()
	write := func(name, line string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(line), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.log", "invalid\n"+strings.Repeat("x", 70000)+"\n"+sample+"\r\n")
	write("broken.log.gz", "broken")
	write("skip.txt", sample)
	var gz strings.Builder
	z := gzip.NewWriter(&gz)
	earlier := strings.Replace(sample, "2.5", "1.5", 1)
	if _, err := z.Write([]byte(earlier)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	write("b.gz", gz.String())
	files, err := Discover(root)
	if err != nil || len(files) != 3 {
		t.Fatal(files, err)
	}
	var reports int
	d := Load(files, Caddy, nil, func(Progress) { reports++ })
	if reports < 3 || d.Valid != 2 || d.Invalid != 2 || len(d.Issues) != 1 || d.Entries[0].Raw != earlier || d.Entries[1].Raw != sample {
		t.Fatalf("%+v", d)
	}
	path := filepath.Join(root, "skip.txt")
	files, err = Discover(path)
	if err != nil || len(files) != 1 || files[0] != path {
		t.Fatal(files, err)
	}
	if _, err = Discover(t.TempDir()); err == nil {
		t.Error("empty directory")
	}
}
