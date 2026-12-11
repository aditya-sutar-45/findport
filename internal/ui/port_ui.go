// Package ui
package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/aditya-sutar-45/findport/internal/port"
)

type ProcessesModel struct {
	processes          []*port.Process
	cursor             int
	selected           int
	confirmationDialog bool
	confirmationCursor int
	confirmation       int
}

func NewModel(processes []*port.Process) *ProcessesModel {
	return &ProcessesModel{
		processes:          processes,
		cursor:             0,
		selected:           -1,
		confirmationDialog: false,
		confirmationCursor: 0,
		confirmation:       0,
	}
}

func (m *ProcessesModel) Init() tea.Cmd { return nil }

func (m *ProcessesModel) View() tea.View {
	if m.confirmationDialog {
		var view strings.Builder

		fmt.Fprintf(&view, "the process %d:%s will be killed:\n", m.processes[m.selected].PID, m.processes[m.selected].Name)
		if m.confirmationCursor == 0 {
			fmt.Fprintf(&view, "> No\n Yes\n")
		} else {
			fmt.Fprintf(&view, " No\n> Yes\n")
		}

		return tea.NewView(view.String())
	}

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

func (m *ProcessesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "up":
		if m.confirmationDialog {
			m.toggleConfirmation()
		} else {
			if m.cursor > 0 {
				m.cursor--
			}
		}

	case "down":
		if m.confirmationDialog {
			m.toggleConfirmation()
		} else {
			if m.cursor < len(m.processes)-1 {
				m.cursor++
			}
		}
	case "enter":
		if m.confirmationDialog {
			m.confirmation = m.confirmationCursor
			if m.confirmation == 1 {
				return m, tea.Quit
			} else {
				m.confirmationDialog = false
			}
		} else {
			m.selected = m.cursor
			m.confirmationDialog = true
		}
	case "q", "esc", "ctrl+c":
		return m, tea.Quit
	}

	return m, nil
}

func (m *ProcessesModel) toggleConfirmation() {
	if m.confirmationCursor == 0 {
		m.confirmationCursor = 1
	} else {
		m.confirmationCursor = 0
	}
}

func (m *ProcessesModel) IsConfirmed() bool {
	if m.confirmation == 1 {
		return true
	} else {
		return false
	}
}

func (m *ProcessesModel) SelectedProcess() (*port.Process, error) {
	if m.selected < 0 || m.selected >= len(m.processes) {
		return nil, fmt.Errorf("no process selected")
	}
	return m.processes[m.selected], nil
}
