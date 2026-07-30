package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

// model is the Bubble Tea model for taskman's interactive UI.
// This is a bare-bones starting point — no styling yet.
type model struct {
	store *Store
	tasks []Task
	// TODO: cursor position, selected filters, etc.
}

func newModel(store *Store) model {
	return model{
		store: store,
		tasks: store.Tasks,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	if len(m.tasks) == 0 {
		return "No tasks yet.\n\nPress q to quit.\n"
	}

	s := "taskman\n\n"
	for _, t := range m.tasks {
		s += formatTask(t) + "\n"
	}
	s += "\nPress q to quit.\n"
	return s
}

func runTUI(store *Store) {
	p := tea.NewProgram(newModel(store))
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running UI:", err)
		os.Exit(1)
	}
}
