package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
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
// every card at index 1 and beyond renders as "??" regardless of its
// actual value.
func (m Model) viewPlayerTurn() string {
	var b strings.Builder

	b.WriteString("Dealer: ")
	for i, c := range m.dealer.Cards {
		if i == 0 {
			b.WriteString(c.String())
		} else {
			b.WriteString(" ??")
		}
	}
	b.WriteString("\n")

	b.WriteString(fmt.Sprintf("You:    %s  (%d)\n", handString(m.player), m.player.Value()))
	b.WriteString("\n[H] Hit   [S] Stand\n")

	return b.String()
}

// handString renders a hand's cards space separated, e.g. "K 9".
func handString(h *core.Hand) string {
	parts := make([]string, len(h.Cards))
	for i, c := range h.Cards {
		parts[i] = c.String()
	}
	return strings.Join(parts, " ")
}
