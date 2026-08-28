package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

// updateRoundOver handles input on the result screen: Enter starts a new
// round (back to Betting with fresh empty hands), Q leaves to the menu.
func (m Model) updateRoundOver(msg tea.Msg) (tea.Model, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch km.String() {
	case "enter":
		m.player = &core.Hand{}
		m.dealer = &core.Hand{}
		m.phase = PhaseBetting
	case "q":
		m.phase = PhaseMenu
	}
	return m, nil
}

// viewRoundOver shows both hands in full, no concealment, plus the
// outcome in plain words.
func (m Model) viewRoundOver() string {
	return fmt.Sprintf(
		"Dealer: %s  (%d)\nYou:    %s  (%d)\n\n%s\n\nPress Enter to play again, Q to return to menu\n",
		handString(m.dealer), m.dealer.Value(),
		handString(m.player), m.player.Value(),
		outcomeText(m.outcome),
	)
}
