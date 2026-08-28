package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
	"github.com/willGabriell/blackjack-tui/internal/ui"
)

// updateBetting handles input on the betting screen. This sprint has no
// real betting yet, Enter just deals a fresh round and Q returns to the
// menu.
func (m Model) updateBetting(msg tea.Msg) (tea.Model, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch km.String() {
	case "enter":
		if m.deck == nil {
			m.deck = core.NewDeck()
			m.deck.Shuffle()
		}
		m.player = &core.Hand{}
		m.dealer = &core.Hand{}
		// Deal in real order: player, dealer, player, dealer.
		for range 2 {
			if c, ok := m.deck.Draw(); ok {
				m.player.AddCard(c)
			}
			if c, ok := m.deck.Draw(); ok {
				m.dealer.AddCard(c)
			}
		}
		m.phase = PhasePlayerTurn
	case "q":
		m.phase = PhaseMenu
	}
	return m, nil
}

// viewBetting renders the betting placeholder screen.
func (m Model) viewBetting() string {
	return ui.RenderMessageFrame(
		"Place your bet",
		"Betting is not implemented yet, press Enter to deal a round.",
		"[Enter] deal  [Q] quit",
	)
}
