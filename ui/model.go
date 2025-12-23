package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	choices  []string
	cursor   int
	selected map[int]struct{}
}

func InitModel() model {
	return model{

		choices:  []string{"scanner", "osint", "web", "tls"},
		selected: make(map[int]struct{}),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		// The "up" and "k" keys move the cursor up
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		// The "down" and "j" keys move the cursor down
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		// The "enter" key and the spacebar (a literal space) toggle
		// the selected state for the item that the cursor is pointing at.
		case "enter", " ":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}

func (m model) View() string {

	// --- NXTR ASCII Banner ---
	banner := `
 _   _  __  __ _______ _____
| \ | | \ \/ /|__   __|  __ \
|  \| |  \  /    | |  | |__) |
| . ` + "`" + ` |  /  \    | |  |  _  /
| |\  | / /\ \   | |  | | \ \
|_| \_|/_/  \_\  |_|  |_|  \_\

 N  E  X  U  M  T  R  A  C  E
`

	// Center the banner (adjust width if needed)
	centeredBanner := lipgloss.PlaceHorizontal(
		60, // adjust to your terminal width
		lipgloss.Center,
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF2EC4")). // neon pink
			Bold(true).
			Render(banner),
	)

	// --- Legal Disclaimer ---
	legal := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888")).
		Italic(true).
		Render("Use this tool responsibly. Authorized security testing only.")

	// --- Header ---
	s := centeredBanner + "\n\n" + legal + "\n\n"
	s += "Choose type of scan?\n\n"

	// --- Choices ---
	for i, choice := range m.choices {

		cursor := " " // no cursor
		if m.cursor == i {
			cursor = ">" // cursor
		}

		checked := " " // not selected
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}

	// --- Footer ---
	s += "\nPress q to quit.\n"

	return s
}
