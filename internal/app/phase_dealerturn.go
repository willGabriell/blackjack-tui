package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
	"github.com/willGabriell/blackjack-tui/internal/ui"
)

// updateDealerTurn resolves the dealer's play synchronously: this sprint
// has no animation, the dealer draws up to the rule in core.ShouldDealerDraw
// and the round resolves in a single call. Sprint 4 will turn this into a
// multi step animated sequence without needing to change the state
// machine shape, which is why this stays a real phase in the enum and in
// Update's dispatch table even though it never actually waits for a
// keypress today.
func (m Model) updateDealerTurn(msg tea.Msg) (tea.Model, tea.Cmd) {
	for core.ShouldDealerDraw(m.dealer) {
		card, ok := m.deck.Draw()
		if !ok {
			break
		}
		m.dealer.AddCard(card)
	}
	m.outcome = core.ResolveRound(m.player, m.dealer)
	m.phase = PhaseRoundOver
	return m, nil
}

// viewDealerTurn is effectively unreachable this sprint since the phase
// resolves the instant it is entered, but it is implemented anyway in
// case a render happens to land on this phase for a single frame.
func (m Model) viewDealerTurn() string {
	return ui.RenderTable(ui.TableState{
		PlayerHand:     m.player.Cards,
		DealerHand:     m.dealer.Cards,
		DealerRevealed: len(m.dealer.Cards),
		PlayerTotal:    m.player.Value(),
		DealerTotal:    m.dealer.Value(),
		Message:        "Dealer is playing...",
		HelpText:       "",
	})
}
