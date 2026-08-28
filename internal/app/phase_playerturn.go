package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
	"github.com/willGabriell/blackjack-tui/internal/ui"
)

// updatePlayerTurn handles input while the player is deciding to hit or
// stand.
func (m Model) updatePlayerTurn(msg tea.Msg) (tea.Model, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch km.String() {
	case "h":
		if c, ok := m.deck.Draw(); ok {
			m.player.AddCard(c)
		}
		if m.player.IsBust() {
			m.outcome = core.ResolveRound(m.player, m.dealer)
			m.phase = PhaseRoundOver
		}
	case "s":
		// Dealer resolution is synchronous this sprint: delegate to the
		// dealer phase's handler immediately instead of waiting for the
		// next keypress, otherwise the round would appear frozen after
		// standing.
		m.phase = PhaseDealerTurn
		return m.updateDealerTurn(msg)
	}
	return m, nil
}

// viewPlayerTurn renders the player's full hand and the dealer's hand
// with the hole card concealed: only the dealer's first card is shown,
// concealment itself is handled by ui.RenderHand, this just decides how
// many dealer cards are visible.
func (m Model) viewPlayerTurn() string {
	return ui.RenderTable(ui.TableState{
		PlayerHand:     m.player.Cards,
		DealerHand:     m.dealer.Cards,
		DealerRevealed: 1,
		PlayerTotal:    m.player.Value(),
		DealerTotal:    0, // concealed: hole card not revealed yet
		Message:        m.message,
		HelpText:       "[H] hit  [S] stand",
	})
}
