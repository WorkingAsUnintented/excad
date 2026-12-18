package main

import (
	"excad/internal/ui"

	tea "charm.land/bubbletea/v2"
)

type app struct {
	ui.Model
	updates <-chan update
}

func (m *app) Init() tea.Cmd {
	return func() tea.Msg { return <-m.updates }
}
func (m *app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch event := msg.(type) {
	case tea.WindowSizeMsg:
		m.Resize(event.Width, event.Height)
	case tea.PasteMsg:
		m.Paste(event.Content)
	case tea.KeyPressMsg:
		key := event.String()
		if event.Text != "" {
			key = "text:" + event.Text
		}
		if m.Key(key) {
			return m, tea.Quit
		}
	case update:
		event.apply(&m.Model)
		if event.data == nil {
			return m, m.Init()
		}
	}
	return m, nil
}
func terminal(model ui.Model, ch <-chan update) error {
	m := &app{Model: model, updates: ch}
	m.Resize(80, 24)
	_, err := tea.NewProgram(m).Run()
	return err
}

func (m *app) View() tea.View {
	v := tea.NewView(m.Model.View())
	v.AltScreen = true
	return v
}
