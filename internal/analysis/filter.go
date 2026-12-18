package analysis

import (
	"regexp"
	"strings"
	"time"

	"excad/internal/i18n"
	"excad/internal/logs"
)

type Filter struct {
	// Keep the raw value separate from the label, even if it contains "=".
	Label, Value string
	Match        func(*logs.Entry) bool
}

func Equal(d Dimension, value string) Filter {
	f := Filter{Label: string(d), Value: value, Match: func(e *logs.Entry) bool { return d.Value(e) == value }}
	if d.IsJSON() {
		return f.Cached()
	}
	return f
}
func Failed(e *logs.Entry) bool { return e.Status >= 400 && e.Status < 600 }

var Errors = Filter{Label: "Erreurs 4xx/5xx", Match: Failed}

func Search(expr string, regex bool) (Filter, error) {
	if !regex {
		needle := strings.ToLower(expr)
		return Filter{Label: "Texte", Value: expr, Match: func(e *logs.Entry) bool {
			return strings.Contains(e.Raw, expr) || strings.Contains(strings.ToLower(e.Raw), needle)
		}}, nil
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return Filter{}, err
	}
	return Filter{Label: "Regex", Value: expr, Match: func(e *logs.Entry) bool { return re.MatchString(e.Raw) }}, nil
}

// Cached evaluates an expensive predicate at most once per immutable entry.
// Use one cache per search, shared by its descendants in the navigation stack.
func (f Filter) Cached() Filter {
	results := make(map[*logs.Entry]bool)
	match := f.Match
	f.Match = func(e *logs.Entry) bool {
		v, ok := results[e]
		if !ok {
			v = match(e)
			results[e] = v
		}
		return v
	}
	return f
}

// Period includes the entire last unit typed by the user, including a full
// calendar day on either side of a daylight saving transition.
func Period(input string) (Filter, error) {
	start, end, both := strings.Cut(input, "..")
	if !both {
		end = start
	}
	start, end = strings.TrimSpace(start), strings.TrimSpace(end)
	parse := func(s string, upper bool) (time.Time, error) {
		if s == "" {
			return time.Time{}, nil
		}
		for _, layout := range []string{"2006-01-02", "2006-01-02 15:04", "2006-01-02 15:04:05"} {
			if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
				if upper {
					switch len(layout) {
					case 10:
						t = t.AddDate(0, 0, 1)
					case 16:
						t = t.Add(time.Minute)
					default:
						t = t.Add(time.Second)
					}
				}
				return t, nil
			}
		}
		return time.Time{}, i18n.Errorf("invalid date · YYYY-MM-DD [HH:MM[:SS]]", "date invalide · AAAA-MM-JJ [HH:MM[:SS]]")
	}
	a, err := parse(start, false)
	if err != nil {
		return Filter{}, err
	}
	b, err := parse(end, true)
	if err != nil {
		return Filter{}, err
	}
	if a.IsZero() && b.IsZero() || !b.IsZero() && !b.After(a) {
		return Filter{}, i18n.Errorf("empty or reversed time range", "période vide ou inversée")
	}
	return Filter{Label: "Période", Value: input, Match: func(e *logs.Entry) bool { return !e.At.Before(a) && (b.IsZero() || e.At.Before(b)) }}, nil
}

func Select(entries []logs.Entry, filters []Filter) []*logs.Entry {
	out := make([]*logs.Entry, 0, len(entries))
next:
	for i := range entries {
		for _, f := range filters {
			if !f.Match(&entries[i]) {
				continue next
			}
		}
		out = append(out, &entries[i])
	}
	return out
}
