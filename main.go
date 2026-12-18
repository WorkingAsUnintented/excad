package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"excad/internal/i18n"
	"excad/internal/logs"
	"excad/internal/traffic"
	"excad/internal/ui"
)

type update struct {
	progress logs.Progress
	data     *logs.Data
}

func load(files []string, rules traffic.Rules) <-chan update {
	ch := make(chan update, 1)
	go func() {
		data := logs.Load(files, logs.Caddy, rules.Classify, func(p logs.Progress) {
			select {
			case ch <- update{progress: p}:
			default:
			}
		})
		ch <- update{data: data}
		close(ch)
	}()
	return ch
}
func (u update) apply(m *ui.Model) {
	if u.data != nil {
		m.Ready(u.data)
	} else {
		m.Progress = u.progress
	}
}

type options struct {
	lang        i18n.Language
	path, rules string
}

func parseOptions(args []string, out io.Writer) (options, error) {
	opts := options{lang: i18n.English, path: "."}
	fs := flag.NewFlagSet("excad", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main prints parse errors once.
	fs.StringVar(&opts.rules, "rules", "", "classification rules")
	fs.Func("lang", "interface language", func(s string) error {
		switch i18n.Language(s) {
		case i18n.English, i18n.French:
			opts.lang = i18n.Language(s)
			return nil
		default:
			return errors.New("expected en or fr")
		}
	})
	fs.Usage = func() {
		fmt.Fprintln(out, opts.lang.Text(
			"Usage: excad [--lang en|fr] [--rules rules.json] [file or directory]\nScans the current directory by default. Press F2 to switch languages.\n  --lang en|fr    Interface language (default: en)\n  --rules FILE    JSON traffic classification rules",
			"Usage : excad [--lang en|fr] [--rules règles.json] [fichier ou répertoire]\nAnalyse le répertoire courant par défaut. F2 change la langue.\n  --lang en|fr    Langue de l’interface (par défaut : en)\n  --rules FICHIER Règles de classification JSON"))
	}
	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 1 {
		return opts, errors.New(opts.lang.Text("expected one path · excad -h", "un seul chemin attendu · excad -h"))
	}
	if fs.NArg() == 1 {
		opts.path = fs.Arg(0)
	}
	return opts, nil
}

func run() error {
	opts, err := parseOptions(os.Args[1:], os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	files, err := logs.Discover(opts.path)
	if err != nil {
		return errors.New(opts.lang.ErrorText(err))
	}
	rules, err := traffic.Load(opts.rules)
	if err != nil {
		return fmt.Errorf("%s %s", opts.lang.Text("classification:", "classification :"), opts.lang.ErrorText(err))
	}
	model := ui.Model{Language: opts.lang}
	if opts.rules != "" {
		model.CustomLabels = make(map[string]bool)
		for _, rule := range rules {
			model.CustomLabels[rule.Class] = true
			model.CustomLabels[rule.Reason] = true
		}
	}
	return terminal(model, load(files, rules))
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "excad ·", err)
		os.Exit(1)
	}
}
