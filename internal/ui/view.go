package ui

import (
	"fmt"
	"os"
	"strings"
	"unicode"

	a "excad/internal/analysis"

	"github.com/charmbracelet/x/ansi"
)

const (
	cyan     = "1;96"
	dim      = "37"
	white    = "1;97"
	yellow   = "1;93"
	red      = "1;91"
	band     = "97;48;5;237"
	active   = "1;30;106"
	selected = "97;48;5;24"
)

var plain = os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb"

func style(code, s string) string {
	if plain || code == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

// Never pass terminal control sequences from a log, filename or search to stdout.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return '�'
		}
		return r
	}, s)
}
func width(s string) int { return ansi.StringWidth(clean(s)) }
func skip(s string, n int) string {
	if n <= 0 {
		return s
	}
	return ansi.TruncateLeft(clean(s), n, "")
}
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	t := ansi.Truncate(clean(s), w, "…")
	return t + strings.Repeat(" ", max(0, w-ansi.StringWidth(t)))
}
func tail(s string, w int) string {
	if n := width(s); n > w {
		return "…" + skip(s, n-w+1)
	}
	return s
}

func (m *Model) header() []string {
	w := m.Width
	var trail []string
	for _, p := range m.stack {
		trail = append(trail, m.label(p.title))
	}
	trail = append(trail, m.label(m.title))
	crumb := tail(strings.Join(trail, " › "), w-2)
	fs := fmt.Sprintf(m.Text(" Filters [%d] ", " Filtres [%d] "), len(m.filters))
	if len(m.filters) == 0 {
		fs += m.Text("none", "aucun")
	}
	part := max(8, (w-width(fs)+3)/max(1, len(m.filters))-3)
	for i, f := range m.filters {
		if i > 0 {
			fs += "  ·  "
		}
		fs += ansi.Truncate(clean(m.filterLabel(f)), part, "…")
		if len(fs) > w*4 {
			break
		}
	}
	if m.headHeight() == 1 {
		return []string{style(cyan, fit(" "+crumb, w))}
	}
	s := m.stats
	summary := fmt.Sprintf(" %s   %s   %s (%.1f%%)", m.count(s.Count, "request", "requête"), m.count(s.IPs, "IP", "IP"), m.count(s.Errors, "error", "erreur"), percent(s.Errors, s.Count))
	if w < 52 {
		summary = fmt.Sprintf(" %d req.  %d IP  %d err. (%.1f%%)", s.Count, s.IPs, s.Errors, percent(s.Errors, s.Count))
	}
	if m.headHeight() == 3 {
		return []string{style(cyan, fit(" "+crumb, w)), style(white, fit(summary, w)), style(yellow, fit(fs, w))}
	}
	title := " EXCAD   "
	if s.Count > 0 {
		layout := m.Text("2006-01-02 15:04", "02/01/2006 15:04")
		if w < 50 {
			layout = m.Text("01-02 15:04", "02/01 15:04")
		}
		title += s.First.Format(layout) + " → " + s.Last.Format(layout) + "   "
	}
	title += m.count(m.Progress.Total, "file", "fichier")
	if m.Progress.Invalid > 0 {
		title += " · " + m.invalidLines(m.Progress.Invalid)
	}
	if len(m.data.Issues) > 0 {
		title += " · " + m.count(len(m.data.Issues), "warning", "alerte")
	}
	sent, received, mean, p95 := m.size(s.Sent), m.size(s.Received), duration(s.Mean), duration(s.P95)
	metrics := fmt.Sprintf(m.Text(" Sent %s   Received %s   Mean %s   P95 %s", " Envoi %s   Réception %s   Moy. %s   P95 %s"), sent, received, mean, p95)
	if width(metrics) > w {
		metrics = fmt.Sprintf(m.Text(" ↑%s  ↓%s  Mean %s  P95 %s", " ↑%s  ↓%s  Moy. %s  P95 %s"), sent, received, mean, p95)
	}
	return []string{style(cyan, fit(title, w)), style(white, fit(summary, w)), style(dim, fit(metrics, w)), fit(" "+crumb, w), style(yellow, fit(fs, w))}
}

func (m *Model) tableLine(row int) string {
	w := m.Width
	focus := row == m.row
	base, mark := "", "  "
	if row < 0 {
		base = band
		if m.left > m.firstVisible() {
			mark = "‹ "
		}
	} else if focus {
		base = selected
		mark = "› "
	}
	if m.kind == rawJSON {
		if row < 0 {
			return style(band, fit(m.Text(" Original JSON     ← → scroll", " JSON original     ← → défiler"), w))
		}
		return style(base, fit(mark+skip(m.lines[row], m.offset), w))
	}
	var b strings.Builder
	b.WriteString(style(base, fit(mark, min(2, w))))
	w -= 2
	for i := m.left; i < len(m.columns) && w > 0; i++ {
		c := m.columns[i]
		if c.hidden {
			continue
		}
		cw := min(m.columnWidth(i), w)
		if m.kind == detail && i == 1 {
			cw = w
		}
		code := base
		var s string
		if row < 0 {
			s = m.label(c.name)
			if i == m.sort {
				if m.desc {
					s = "↓" + s
				} else {
					s = "↑" + s
				}
			}
			if i == m.col {
				code = active
				if plain {
					s = ">" + s
				}
			}
		} else {
			s = m.cell(row, i)
			if m.kind == requests && c.dim == a.Timestamp && cw >= 19 && cw < 36 && (!focus || m.offset == 0) {
				layout := "2006-01-02 15:04:05"
				if cw >= 23 {
					layout += ".000"
				}
				s = m.rows[row].At.Format(layout)
			}
			if focus && (m.kind == detail && i == 1 || m.kind != detail && i == m.col) {
				s = skip(s, m.offset)
			}
			if focus && i == m.col {
				code = active
			}
			if !focus {
				switch {
				case m.kind == home && row == 1 || m.kind == groups && i == 4 && m.groups[row].Errors > 0 || m.kind == requests && c.dim == a.Status && a.Failed(m.rows[row]):
					code = red
				case m.kind == home && i == 4 || m.kind == groups && i == 2:
					code = cyan
				case i == 0:
					code = white
				}
			}
		}
		numeric := m.kind == home && (i == 1 || i == 3) || m.kind == groups && (i == 1 || i >= 3 && i <= 9) || m.kind == requests && (c.dim == a.Duration || c.dim == a.Sent || c.dim == a.Received)
		if numeric && width(s) < cw {
			s = strings.Repeat(" ", cw-width(s)) + s
		}
		b.WriteString(style(code, fit(s, cw)))
		w -= cw
		if w > 0 {
			b.WriteString(style(base, " "))
			w--
		}
	}
	if w > 0 {
		b.WriteString(style(base, strings.Repeat(" ", w)))
	}
	return b.String()
}

func (m *Model) panelLine(i int) string {
	switch m.panel {
	case menu:
		act := m.actions()[i]
		k := act.key
		if k == "enter" {
			k = m.Text("Enter", "Entrée")
		}
		if k == "esc" {
			k = m.Text("Esc", "Échap")
		}
		if k == "f2" {
			k = "F2"
		}
		return fmt.Sprintf("%-8s%s", k, m.label(act.label))
	case filters:
		return m.filterLabel(m.filters[i])
	case columns:
		c := m.columns[i]
		mark := "●"
		if c.hidden {
			mark = "○"
		}
		return fmt.Sprintf("%s  %-23s %d", mark, m.label(c.name), m.columnWidth(i))
	case issues:
		if i == 0 {
			return strings.Join([]string{m.count(m.Progress.Total, "file", "fichier"), m.count(m.Progress.Valid, "request", "requête"), m.invalidLines(m.Progress.Invalid), m.count(len(m.data.Issues), "warning", "alerte")}, " · ")
		}
		issue := m.data.Issues[i-1]
		return issue.File + " · " + m.ErrorText(issue.Err)
	}
	return ""
}
func (m *Model) focus() string {
	if m.panel != "" {
		if m.panelLength() > 0 {
			return m.panelLine(m.choice)
		}
		return ""
	}
	if m.length() == 0 {
		return m.Text("No results", "Aucun résultat")
	}
	switch m.kind {
	case rawJSON:
		return m.lines[m.row]
	case detail:
		return m.cell(m.row, 1)
	default:
		return m.cell(m.row, m.col)
	}
}
func (m *Model) help() (string, string) {
	t := m.Text
	back := t("Tab Menu  Esc Back  q Quit", "Tab Menu  Échap Retour  q Quitter")
	browse := t("↑↓ Choose  ←→ Scroll", "↑↓ Choisir  ←→ Défiler")
	switch m.panel {
	case menu:
		return t("↑↓ Choose  Enter Run  Esc Close", "↑↓ Choisir  Entrée Exécuter  Échap Fermer"), t("F2 Language  ←→ Scroll  PgUp/PgDn Page", "F2 Langue  ←→ Défiler  PgUp/PgDn Page")
	case filters:
		return t("Enter Remove  Esc Close", "Entrée Retirer  Échap Fermer"), browse
	case columns:
		return t("Space Show/hide  Enter Select  Esc Close", "Espace Afficher/masquer  Entrée Sélectionner  Échap Fermer"), browse
	case issues:
		return t("Esc Close", "Échap Fermer"), browse
	case search, regex, period:
		return t("Enter Apply  Esc Cancel", "Entrée Appliquer  Échap Annuler"), t("Backspace Delete  Ctrl+U Clear", "Retour arrière Corriger  Ctrl+U Effacer")
	}
	more := back + t("  t Filters  / Search  c Columns", "  t Filtres  / Chercher  c Colonnes")
	switch m.kind {
	case detail:
		return t("Enter Open / filter  j JSON  i Follow IP  ←→ Scroll", "Entrée Ouvrir / filtrer  j JSON  i Suivre IP  ←→ Défiler"), back
	case rawJSON:
		return t("Enter Filter  b Group by field  ←→ Scroll  i Follow IP", "Entrée Filtrer  b Regrouper ce champ  ←→ Défiler  i Suivre IP"), back
	case requests:
		return t("Enter Details  f Filter  i Follow IP  g Group by  s Sort", "Entrée Détail  f Filtrer  i Suivre IP  g Regrouper  s Trier"), more
	case groups:
		return t("Enter Explore  g Group by  ←→ Column  s Sort  +/- Width", "Entrée Explorer  g Regrouper  ←→ Colonne  s Trier  +/- Largeur"), more
	}
	return t("Enter Explore  ↑↓ Row  ←→ Column  s Sort  p Time range", "Entrée Explorer  ↑↓ Ligne  ←→ Colonne  s Trier  p Période"), back + t("  F2 Language  / Search  t Filters  r Regex", "  F2 Langue  / Chercher  t Filtres  r Regex")
}
func (m *Model) formLine(i int) string {
	if i == 0 {
		return style(active, fit(" ❯ "+tail(m.input+"▏", m.Width-4), m.Width))
	}
	if i == 1 && m.notice != nil {
		return style(red, fit(" "+m.ErrorText(m.notice), m.Width))
	}
	if i == 2 {
		hint := m.Text("Case-insensitive text search in the original JSON", "Texte littéral, sans distinction de casse, dans le JSON d’origine")
		if m.panel == regex {
			hint = m.Text("Go regex on the original JSON · (?i) to ignore case", "Regex Go sur le JSON d’origine · (?i) pour ignorer la casse")
		}
		if m.panel == period {
			hint = m.Text("YYYY-MM-DD [HH:MM[:SS]] .. YYYY-MM-DD [HH:MM[:SS]]", "AAAA-MM-JJ [HH:MM[:SS]] .. AAAA-MM-JJ [HH:MM[:SS]]")
		}
		return fit(" "+hint, m.Width)
	}
	if i == 3 && m.panel == period {
		return fit(m.Text(" Single date or inclusive range · either endpoint can be left blank", " Une date seule ou un intervalle inclusif · une borne peut rester vide"), m.Width)
	}
	return ""
}

func (m *Model) View() string {
	w, h := max(1, m.Width), max(1, m.Height)
	if m.data == nil {
		p := m.Progress
		title := style(cyan, fit(m.Text(" EXCAD   Loading…", " EXCAD   Lecture en cours…"), w))
		if h == 1 {
			return title
		}
		return title + "\n" + fit(fmt.Sprintf(" %d/%d  %s  ·  %s  ·  %s", p.Current, p.Total, p.File, m.count(p.Valid, "request", "requête"), m.invalidLines(p.Invalid)), w)
	}
	lines := m.header()
	n, pos := m.length(), m.row
	if m.panel != "" {
		n, pos = m.panelLength(), m.choice
		lines = append(lines, style(band, fit(" "+m.label(string(m.panel)), w)))
	} else {
		lines = append(lines, m.tableLine(-1))
	}
	for i := 0; i < m.bodyHeight(); i++ {
		s := ""
		switch {
		case m.editing():
			s = m.formLine(i)
		case n == 0 && i == 0:
			s = fit(m.Text(" No results", " Aucun résultat"), w)
		case m.panel != "" && i+m.scroll < n:
			idx := i + m.scroll
			if idx == pos {
				s = style(selected, fit("› "+skip(m.panelLine(idx), m.panelOffset), w))
			} else {
				s = fit("  "+m.panelLine(idx), w)
			}
		case m.panel == "" && i+m.top < n:
			s = m.tableLine(i + m.top)
		}
		lines = append(lines, s)
	}
	if m.footHeight() >= 3 {
		status := fmt.Sprintf(" %d/%d   ", min(n, pos+1), n)
		if m.panel == "" {
			status += skip(m.focus(), m.offset)
		} else {
			status += m.label(string(m.panel))
		}
		if m.notice != nil {
			status = " " + m.ErrorText(m.notice)
		}
		lines = append(lines, style(band, fit(status, w)))
	}
	keys, more := m.help()
	if m.footHeight() == 1 {
		keys = m.Text("Tab Menu  Esc Back  Enter Explore", "Tab Menu  Échap Retour  Entrée Explorer")
	}
	lines = append(lines, style(cyan, fit(" "+keys, w)))
	if m.footHeight() >= 2 {
		lines = append(lines, fit(" "+more, w))
	}
	return strings.Join(lines[:min(h, len(lines))], "\n")
}
