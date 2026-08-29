package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
	"github.com/willGabriell/blackjack-tui/internal/ui"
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
		m.playerRevealed = 0
		m.dealerRevealed = 0
		m.phase = PhaseBetting
	case "q":
		m.phase = PhaseMenu
	}
	return m, nil
}

// viewRoundOver shows both hands in full, no concealment, plus the
// outcome in plain words.
func (m Model) viewRoundOver() string {
	return ui.RenderTable(ui.TableState{
		PlayerHand:     m.player.Cards,
		DealerHand:     m.dealer.Cards,
		DealerRevealed: len(m.dealer.Cards),
		PlayerTotal:    m.player.Value(),
		DealerTotal:    m.dealer.Value(),
		Banner:         ui.RenderOutcomeBanner(m.outcome),
		HelpText:       "[Enter] play again  [Q] menu",
	})
}
