// Package traffic applies ordered, explainable rules to individual requests.
package traffic

import (
	"bytes"
	_ "embed"
	"encoding/json"

	"io"
	"os"
	"regexp"
	"strconv"

	"excad/internal/i18n"
	"excad/internal/logs"
)

//go:embed rules.json
var defaults []byte

type Rule struct {
	Class, Reason                                                   string
	Agent, Path, IP, Domain, Status, Method, Referer, Accept, Fetch string
	tests                                                           []func(*logs.Entry) bool
}
type Rules []Rule

func Load(path string) (Rules, error) {
	b := defaults
	if path != "" {
		var err error
		b, err = os.ReadFile(path)
		if err != nil {
			return nil, err
		}
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var rules Rules
	if err := dec.Decode(&rules); err != nil {
		return nil, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, i18n.Errorf("unexpected data at the end of the rules file", "fin du fichier de règles invalide")
	}
	for i := range rules {
		r := &rules[i]
		fields := []struct {
			expr  string
			value func(*logs.Entry) string
		}{
			{r.Agent, func(e *logs.Entry) string { return e.Agent }},
			{r.Path, func(e *logs.Entry) string { return e.Path }},
			{r.IP, func(e *logs.Entry) string { return e.IP }},
			{r.Domain, func(e *logs.Entry) string { return e.Domain }},
			{r.Status, func(e *logs.Entry) string { return strconv.Itoa(e.Status) }},
			{r.Method, func(e *logs.Entry) string { return e.Method }},
			{r.Referer, func(e *logs.Entry) string { return e.Referer }},
			{r.Accept, func(e *logs.Entry) string { return e.Accept }},
			{r.Fetch, func(e *logs.Entry) string { return e.Fetch }},
		}
		for _, field := range fields {
			if field.expr == "" {
				continue
			}
			re, err := regexp.Compile(field.expr)
			if err != nil {
				return nil, i18n.Errorf("rule %d: %w", "règle %d : %w", i+1, err)
			}
			r.tests = append(r.tests, condition(re, field.value))
		}
		if r.Class == "" || r.Reason == "" || len(r.tests) == 0 {
			return nil, i18n.Errorf("rule %d: class, reason and a condition are required", "règle %d : catégorie, motif et condition requis", i+1)
		}
	}
	return rules, nil
}

// A small per-condition cache avoids repeated matches on common user agents
// and paths without assuming that two requests from one IP are the same.
func condition(re *regexp.Regexp, value func(*logs.Entry) string) func(*logs.Entry) bool {
	cache := make(map[string]bool)
	return func(e *logs.Entry) bool {
		s := value(e)
		if match, ok := cache[s]; ok {
			return match
		}
		match := re.MatchString(s)
		if len(cache) < 2048 {
			cache[s] = match
		}
		return match
	}
}

// Classify is called sequentially by the log reader.
func (rules Rules) Classify(e *logs.Entry) {
next:
	for i := range rules {
		r := &rules[i]
		for _, matches := range r.tests {
			if !matches(e) {
				continue next
			}
		}
		e.Class, e.Reason = r.Class, r.Reason
		return
	}
	e.Class, e.Reason = "Non identifié", "Aucune règle applicable"
}
