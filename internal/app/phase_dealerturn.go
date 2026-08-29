package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/ui"
)

// updateDealerTurn binds no keys: the dealer's hole card reveal and any
// further draws are an animated sequence built by updatePlayerTurn's "s"
// handler when the phase is entered, and resolved by onDealerTurnDone once
// that sequence finishes.
func (m Model) updateDealerTurn(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

// viewDealerTurn renders the dealer's hand as revealed so far. The total
// stays concealed until every dealer card animated in is actually
// revealed, otherwise the hole card's value would leak into the total one
// frame before its own reveal step runs.
func (m Model) viewDealerTurn() string {
	dealerTotal := 0
	if m.dealerRevealed == len(m.dealer.Cards) {
		dealerTotal = m.dealer.Value()
	}
	return ui.RenderTable(ui.TableState{
		PlayerHand:     m.player.Cards,
		DealerHand:     m.dealer.Cards,
		DealerRevealed: m.dealerRevealed,
		PlayerTotal:    m.player.Value(),
		DealerTotal:    dealerTotal,
		Balance:        m.balance,
		Bet:            m.bet,
		Message:        "Dealer is playing...",
		HelpText:       "",
	})
}
