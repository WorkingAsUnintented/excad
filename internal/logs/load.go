package logs

import (
	"bufio"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"excad/internal/i18n"
)

func Discover(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode().IsRegular() {
		return []string{path}, nil
	}
	if !info.IsDir() {
		return nil, i18n.Errorf("%s: expected a file or directory", "%s : fichier ou répertoire attendu", path)
	}
	dir, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, d := range dir {
		name := strings.ToLower(d.Name())
		if d.Type().IsRegular() && (strings.HasSuffix(name, ".log") || strings.HasSuffix(name, ".gz") || strings.HasSuffix(name, ".jsonl") || strings.HasSuffix(name, ".ndjson")) {
			files = append(files, filepath.Join(path, d.Name()))
		}
	}
	if len(files) == 0 {
		return nil, i18n.Errorf("no .log, .gz, .jsonl or .ndjson logs in %s", "aucun journal .log, .gz, .jsonl ou .ndjson dans %s", path)
	}
	return files, nil
}

type FileIssue struct {
	File string
	Err  error
}

type Progress struct {
	File                           string
	Current, Total, Valid, Invalid int
	Issues                         []FileIssue
}

type Data struct {
	Progress
	Entries []Entry
}

// Load sends progress snapshots without exposing the slice under construction.
func Load(files []string, decode Decoder, classify func(*Entry), report func(Progress)) *Data {
	d := new(Data)
	d.Total = len(files)
	for i, path := range files {
		d.Current = i + 1
		d.File = filepath.Base(path)
		report(d.Progress)
		err := readFile(path, func(line string) {
			e, err := decode(line)
			if err != nil {
				d.Invalid++
			} else {
				e.File = d.File
				if classify != nil {
					classify(&e)
				}
				d.Entries = append(d.Entries, e)
				d.Valid++
			}
			if (d.Valid+d.Invalid)%1000 == 0 {
				report(d.Progress)
			}
		})
		if err != nil {
			d.Issues = append(d.Issues, FileIssue{File: d.File, Err: err})
		}
	}
	slices.SortStableFunc(d.Entries, func(a, b Entry) int { return a.At.Compare(b.At) })
	return d
}

func readFile(path string, consume func(string)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 64*1024)
	if magic, _ := r.Peek(2); string(magic) == "\x1f\x8b" || strings.HasSuffix(strings.ToLower(path), ".gz") {
		z, err := gzip.NewReader(r)
		if err != nil {
			return err
		}
		defer z.Close()
		r = bufio.NewReaderSize(z, 64*1024)
	}
	for {
		line, err := r.ReadString('\n')
		if len(line) > 0 {
			consume(strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"))
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
