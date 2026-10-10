package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestViewFitsWindow(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < 40; i++ {
		text := fmt.Sprintf("task %d %s", i, strings.Repeat("long ", 20))
		if err := s.Add(text, "2026-07-28", PriorityHigh, []string{"work"}, ""); err != nil {
			t.Fatal(err)
		}
	}

	const width, height = 60, 20
	var m tea.Model = newModel(s)
	m, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: height})

	check := func(name string) {
		t.Helper()
		view := m.View()
		if h := lipgloss.Height(view); h > height {
			t.Errorf("%s: view is %d lines, window is %d", name, h, height)
		}
		if !strings.Contains(strings.SplitN(view, "\n", 2)[0], "taskman") {
			t.Errorf("%s: header is not on the first line", name)
		}
	}

	check("list")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	check("full help")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	check("add box with full help")
}

func TestCtrlCQuitsFromInput(t *testing.T) {
	var m tea.Model = newModel(newTestStore(t))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("ctrl+c in add mode returned no command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("ctrl+c in add mode did not quit")
	}
}

func TestAddParsesTags(t *testing.T) {
	s := newTestStore(t)
	var m tea.Model = newModel(s)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("buy milk +home +errands")})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if len(s.Tasks) != 1 {
		t.Fatalf("got %d tasks, want 1", len(s.Tasks))
	}
	got := s.Tasks[0]
	if got.Text != "buy milk" {
		t.Errorf("Text = %q, want %q", got.Text, "buy milk")
	}
	if len(got.Tags) != 2 || got.Tags[0] != "home" || got.Tags[1] != "errands" {
		t.Errorf("Tags = %v, want [home errands]", got.Tags)
	}
}
