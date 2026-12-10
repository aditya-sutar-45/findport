// Package ui
package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/aditya-sutar-45/findport/internal/port"
)

type Model struct {
	processes []*port.Process
	cursor    int
	selected  int
}

func NewModel(processes []*port.Process) *Model {
	return &Model{
		processes: processes,
		cursor:    0,
		selected:  -1,
	}
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) View() tea.View {
	var view strings.Builder

	for i, p := range m.processes {
		marker := " "
		if i == m.cursor {
			marker = ">"
		}

		fmt.Fprintf(&view, "%s %d %s %s\n", marker, p.PID, p.Name, p.User)
	}

	return tea.NewView(view.String())
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down":
		if m.cursor < len(m.processes)-1 {
			m.cursor++
		}
	case "enter":
		m.selected = m.cursor
		return m, tea.Quit
	case "q", "esc", "ctrl+c":
		return m, tea.Quit
	}

	return m, nil
}
