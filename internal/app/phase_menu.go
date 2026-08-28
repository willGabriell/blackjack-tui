package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/ui"
)

// updateMenu handles input on the menu screen: Enter starts a game, Q quits.
func (m Model) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch km.String() {
	case "enter":
		m.phase = PhaseBetting
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

// viewMenu renders the menu screen.
func (m Model) viewMenu() string {
	return ui.RenderMenu("[Enter] start  [Q] quit")
}
