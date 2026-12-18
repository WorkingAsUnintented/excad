// Package ui contains the terminal-independent navigation and rendering model.
package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	a "excad/internal/analysis"
	"excad/internal/i18n"
	"excad/internal/logs"
)

type view int

const (
	home view = iota
	groups
	requests
	detail
	rawJSON
)

type column struct {
	name   string
	width  int
	dim    a.Dimension
	hidden bool
	fixed  bool
}
type page struct {
	kind                        view
	title                       string
	dim                         a.Dimension
	entry                       *logs.Entry
	filters                     []a.Filter
	row, top, col, left, offset int
	columns                     []column
	sort                        int
	desc                        bool
}
type overlay string

const (
	menu    overlay = "Actions"
	filters overlay = "Filtres actifs"
	columns overlay = "Colonnes"
	issues  overlay = "Lecture des fichiers"
	search  overlay = "Recherche texte"
	regex   overlay = "Expression régulière"
	period  overlay = "Période locale"
)

type Model struct {
	i18n.Language
	CustomLabels  map[string]bool
	Width, Height int
	Progress      logs.Progress
	data          *logs.Data
	page
	stack                       []page
	rows                        []*logs.Entry
	stats                       a.Stats
	overview                    []a.Overview
	groups                      []a.Group
	lines                       []string
	panel                       overlay
	choice, scroll, panelOffset int
	input                       string
	notice                      error
}

func (m *Model) Ready(data *logs.Data) {
	m.data = data
	m.Progress = data.Progress
	m.page = newPage(home, "Accueil", nil)
	m.rebuild()
	if len(data.Issues) > 0 {
		m.open(issues)
	}
}
func (m *Model) Resize(w, h int) { m.Width = max(1, w); m.Height = max(1, h); m.adjust() }

func newPage(kind view, title string, f []a.Filter) page {
	p := page{kind: kind, title: title, filters: f, sort: -1}
	switch kind {
	case home:
		p.columns = cols("Explorer", 21, "Valeurs", 8, "Plus fréquente", 25, "Requêtes", 9, "Part", 16)
	case groups:
		p.columns = cols("Valeur", 27, "Requêtes", 9, "Part", 16, "IP", 7, "Erreurs", 8, "% err.", 8, "Envoi", 11, "Moyenne", 11, "P95", 11, "Réception", 11, "Début", 19, "Fin", 19)
	case requests:
		p.sort = 0
		for _, d := range []a.Dimension{a.Timestamp, a.Status, a.Method, a.URI, a.IP, a.Domain, a.Duration, a.Sent, a.Class, a.Agent, a.Referer, a.Received, a.Protocol, a.MIME, a.File, a.Host, a.Remote, a.Reason, a.Path, a.Day, a.Hour, a.Minute, a.Family, a.Volume, a.Latency, a.Accept, a.Fetch} {
			w := 18
			switch d {
			case a.Timestamp:
				w = 23
			case a.Status:
				w = 6
			case a.Method:
				w = 8
			case a.URI, a.Agent, a.Path, a.Referer:
				w = 35
			case a.IP:
				w = 24
			case a.Duration, a.Sent, a.Received:
				w = 13
			}
			label := string(d)
			if d == a.Status {
				label = "Code"
			}
			p.columns = append(p.columns, column{name: label, width: w, dim: d, hidden: len(p.columns) >= 15})
		}
	case detail:
		p.columns = cols("Champ", 20, "Valeur", 100)
	}
	return p
}
func cols(pairs ...any) []column {
	var out []column
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, column{name: pairs[i].(string), width: pairs[i+1].(int)})
	}
	return out
}

func (m *Model) rebuild() {
	m.rows = a.Select(m.data.Entries, m.filters)
	m.stats = a.Summary(m.rows)
	m.overview = nil
	m.groups = nil
	m.lines = nil
	switch m.kind {
	case home:
		m.overview = a.Explore(m.rows)
	case groups:
		m.groups = a.Groups(m.rows, m.dim)
	case rawJSON:
		var pretty bytes.Buffer
		if json.Indent(&pretty, []byte(m.entry.Raw), "", "  ") != nil {
			pretty.WriteString(m.entry.Raw)
		}
		m.lines = strings.Split(pretty.String(), "\n")
	}
	m.order()
	m.adjust()
}
func (m *Model) push(p page) {
	m.stack = append(m.stack, m.page)
	m.page = p
	m.rebuild()
}
func (m *Model) back() {
	if n := len(m.stack); n > 0 {
		m.page = m.stack[n-1]
		m.stack[n-1] = page{}
		m.stack = m.stack[:n-1]
		m.rebuild()
	} else {
		m.open(menu)
	}
}
func (m *Model) groupBy(d a.Dimension, extra ...a.Filter) {
	p := newPage(groups, string(d), append(slices.Clone(m.filters), extra...))
	p.dim = d
	p.columns[0].name = string(d)
	p.sort = 1
	p.desc = true
	if d == a.Day || d == a.Hour || d == a.Minute || d == a.Timestamp || d == a.Latency || d == a.Volume {
		p.sort = 0
		p.desc = false
	}
	m.push(p)
}
func (m *Model) list(extra ...a.Filter) {
	p := newPage(requests, "Requêtes", append(slices.Clone(m.filters), extra...))
	m.push(p)
}
func (m *Model) filter(f a.Filter) {
	if m.kind == detail || m.kind == rawJSON {
		m.list(f)
		return
	}
	p := m.page
	p.columns = slices.Clone(m.columns)
	p.filters = append(slices.Clone(m.filters), f)
	p.row = 0
	p.top = 0
	p.offset = 0
	m.push(p)
}

func (m *Model) length() int {
	switch m.kind {
	case home:
		return len(m.overview) + 2
	case requests:
		return len(m.rows)
	case groups:
		return len(m.groups)
	case detail:
		return len(a.Dimensions) + 1
	case rawJSON:
		return len(m.lines)
	}
	return 0
}
func (m *Model) selected() *logs.Entry {
	if m.kind == requests && len(m.rows) > 0 {
		return m.rows[m.row]
	}
	return m.entry
}
func (m *Model) showJSON() {
	if e := m.selected(); e != nil && m.kind != rawJSON {
		p := newPage(rawJSON, "JSON", m.filters)
		p.entry = e
		m.push(p)
	}
}
func (m *Model) explore(value bool) {
	if m.length() == 0 {
		return
	}
	switch m.kind {
	case home:
		switch m.row {
		case 0:
			m.list()
		case 1:
			m.list(a.Errors)
		default:
			item := m.overview[m.row-2]
			if value || m.col >= 2 {
				m.list(a.Equal(item.Dimension, item.Top))
			} else {
				m.groupBy(item.Dimension)
			}
		}
	case groups:
		g := m.groups[m.row]
		f := a.Equal(m.dim, g.Key)
		switch m.col {
		case 3: // Distinct addresses contributing to this group.
			m.groupBy(a.IP, f)
		case 4, 5:
			m.list(f, a.Errors)
		default:
			m.list(f)
		}
	case requests:
		e := m.selected()
		if value {
			d := m.columns[m.col].dim
			m.filter(a.Equal(d, d.Value(e)))
			return
		}
		p := newPage(detail, "Détail", m.filters)
		p.entry = e
		m.push(p)
	case detail:
		if m.row == 0 {
			m.showJSON()
			return
		}
		d := a.Dimensions[m.row-1]
		m.list(a.Equal(d, d.Value(m.entry)))
	case rawJSON:
		m.jsonAction(false)
	}
}
func (m *Model) jsonAction(group bool) {
	d, ok := a.JSONField(m.lines, m.row)
	if !ok {
		m.notice = i18n.Errorf("Select a JSON scalar value", "Sélectionnez une valeur JSON simple")
		return
	}
	if group {
		m.groupBy(d)
	} else {
		m.list(a.Equal(d, d.Value(m.entry)))
	}
}

type action struct{ key, label string }

func (m *Model) actions() []action {
	list := []action{
		{"enter", "Explorer la sélection"},
		{"g", "Regrouper / statistiques"},
		{"l", "Liste chronologique"},
		{"i", "Suivre cette IP"},
		{"f2", "Passer en anglais"},
		{"f", "Filtrer sur la valeur"},
		{"b", "Regrouper par ce champ JSON"},
		{"t", "Voir / retirer les filtres"},
		{"p", "Choisir une période"},
		{"/", "Chercher dans le JSON"},
		{"r", "Expression régulière"},
		{"e", "Erreurs HTTP"},
		{"u", "URI avec / sans paramètres"},
		{"j", "Lire le JSON original"},
		{"s", "Trier par la colonne active"},
		{"c", "Choisir les colonnes"},
		{"+", "Élargir la colonne"},
		{"-", "Réduire la colonne"},
		{"[", "Défiler vers la gauche"},
		{"]", "Défiler vers la droite"},
		{"v", "Bilan de lecture"},
		{"esc", "Retour"},
		{"q", "Quitter"},
	}
	if m.selected() == nil && !(m.kind == groups && m.dim == a.IP) {
		list[3].label = "Regrouper par IP"
	}
	return slices.DeleteFunc(list, func(x action) bool {
		switch x.key {
		case "j":
			return m.selected() == nil || m.kind == rawJSON
		case "s", "c", "+", "-":
			return m.kind > requests
		case "b":
			return m.kind != rawJSON
		case "enter":
			return m.kind == rawJSON
		}
		return false
	})
}
func (m *Model) open(o overlay) {
	m.panel = o
	m.panelOffset = 0
	m.choice = 0
	m.scroll = 0
	m.input = ""
	m.notice = nil
	if o == columns {
		m.choice = m.col
	}
	m.adjust()
}
func (m *Model) panelLength() int {
	switch m.panel {
	case menu:
		return len(m.actions())
	case filters:
		return len(m.filters)
	case columns:
		return len(m.columns)
	case issues:
		return len(m.data.Issues) + 1
	}
	return 0
}
func (m *Model) editing() bool { return m.panel == search || m.panel == regex || m.panel == period }
func (m *Model) submit() {
	var f a.Filter
	var err error
	if m.input == "" {
		m.open("")
		return
	}
	if m.panel == period {
		f, err = a.Period(m.input)
	} else {
		f, err = a.Search(m.input, m.panel == regex)
	}
	if err != nil {
		m.notice = err
		return
	}
	if m.panel != period {
		f = f.Cached()
	}
	m.open("")
	m.filter(f)
}

func (m *Model) panelKey(key string) bool {
	if key == "esc" || key == "tab" {
		m.open("")
		return false
	}
	if m.editing() {
		switch key {
		case "enter":
			m.submit()
		case "backspace":
			r := []rune(m.input)
			if len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		case "ctrl+u":
			m.input = ""
		default:
			if strings.HasPrefix(key, "text:") {
				m.input += key[5:]
			}
		}
		return false
	}
	key = strings.TrimPrefix(key, "text:")
	n := m.panelLength()
	if key == "q" {
		m.open("")
		return false
	}
	if key == "left" || key == "right" {
		m.pan(key == "right")
		return false
	}
	if key != "enter" && key != " " && key != "delete" {
		m.panelOffset = 0
		move(&m.choice, key, m.bodyHeight(), n)
		return false
	}
	if n == 0 {
		m.open("")
		return false
	}
	switch m.panel {
	case menu:
		if key == "delete" {
			return false
		}
		k := m.actions()[m.choice].key
		m.open("")
		return m.Key(k)
	case filters:
		p := m.page
		if p.kind == detail || p.kind == rawJSON {
			p = newPage(requests, "Requêtes", m.filters)
		}
		p.columns = slices.Clone(p.columns)
		p.filters = slices.Delete(slices.Clone(m.filters), m.choice, m.choice+1)
		p.row = 0
		p.top = 0
		p.offset = 0
		m.open("")
		m.push(p)
	case columns:
		if key == "enter" {
			m.columns[m.choice].hidden = false
			m.offset = 0
			m.col = m.choice
			m.open("")
		} else {
			if !m.columns[m.choice].hidden && m.visibleCount() == 1 {
				m.notice = i18n.Errorf("Keep at least one column visible", "Conservez au moins une colonne")
				return false
			}
			m.columns[m.choice].hidden = !m.columns[m.choice].hidden
			if m.columns[m.col].hidden {
				m.col = m.firstVisible()
			}
		}
	case issues:
		m.open("")
	}
	return false
}

func move(row *int, key string, height, n int) {
	switch key {
	case "up":
		*row--
	case "down":
		*row++
	case "pgup":
		*row -= height
	case "pgdown":
		*row += height
	case "home":
		*row = 0
	case "end":
		*row = n - 1
	}
	*row = max(0, min(*row, n-1))
}

// Key accepts symbolic navigation keys and text prefixed with "text:".
func (m *Model) Key(key string) bool {
	if key == "f2" {
		m.Language = m.Language.Toggle()
		return false
	}
	if key == "ctrl+c" {
		return true
	}
	if m.data == nil {
		return key == "text:q" || key == "esc"
	}
	defer m.adjust()
	m.notice = nil
	if m.panel != "" {
		return m.panelKey(key)
	}
	key = strings.TrimPrefix(key, "text:")
	switch key {
	case "q":
		return true
	case "tab", "?", "m":
		m.open(menu)
	case "esc":
		m.back()
	case "enter":
		m.explore(false)
	case "f":
		m.explore(true)
	case "b":
		if m.kind == rawJSON {
			m.jsonAction(true)
		}
	case "g":
		if m.kind != home {
			m.push(newPage(home, "Regrouper", m.filters))
		} else {
			m.row = 2
			m.offset = 0
			m.col = m.firstVisible()
		}
	case "l":
		m.list()
	case "u":
		if m.dim == a.Path {
			m.groupBy(a.URI)
		} else {
			m.groupBy(a.Path)
		}
	case "e":
		m.list(a.Errors)
	case "i":
		if e := m.selected(); e != nil {
			m.list(a.Equal(a.IP, e.IP))
		} else if m.kind == groups && m.dim == a.IP && len(m.groups) > 0 {
			m.list(a.Equal(a.IP, m.groups[m.row].Key))
		} else {
			m.groupBy(a.IP)
		}
	case "j":
		m.showJSON()
	case "t":
		m.open(filters)
	case "v":
		m.open(issues)
	case "c":
		if m.kind <= requests {
			m.open(columns)
		}
	case "p":
		m.open(period)
	case "/":
		m.open(search)
	case "r":
		m.open(regex)
	case "s":
		if m.kind <= requests {
			m.sortByColumn()
		}
	case "+", "=", "-":
		if m.kind <= requests {
			delta := 4
			if key == "-" {
				delta = -4
			}
			c := &m.columns[m.col]
			c.width = max(5, min(m.columnWidth(m.col)+delta, 512))
			c.fixed = true
			m.notice = i18n.NewError(fmt.Sprintf("%s · %d characters", englishLabel(c.name), c.width), fmt.Sprintf("%s · %d caractères", c.name, c.width))
		}
	case "left", "right":
		if m.kind == rawJSON || m.kind == detail {
			m.pan(key == "right")
		} else {
			m.changeColumn(key == "right")
		}
	case "[", "]":
		m.pan(key == "]")
	default:
		m.offset = 0
		move(&m.row, key, m.bodyHeight(), m.length())
	}
	return false
}

func (m *Model) Paste(text string) {
	if m.editing() {
		m.input += strings.TrimRight(text, "\r\n")
	}
}
