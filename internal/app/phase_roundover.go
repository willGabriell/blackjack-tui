package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
	"github.com/willGabriell/blackjack-tui/internal/ui"
)

// updateRoundOver handles input on the result screen: Enter starts a new
// round (back to Betting with fresh empty hands), unless the balance
// dropped below minBet, in which case it resets to the menu instead. Q
// always leaves to the menu without resetting the balance. Either way the
// deck is cleared so betting deals from a freshly shuffled one next round.
func (m Model) updateRoundOver(msg tea.Msg) (tea.Model, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch km.String() {
	case "enter":
		if m.balance < minBet {
			m.phase = PhaseMenu
			m.balance = startingBalance
			m.bet = minBet
		} else {
			m.phase = PhaseBetting
		}
		m.player = &core.Hand{}
		m.dealer = &core.Hand{}
		m.playerRevealed = 0
		m.dealerRevealed = 0
		m.deck = nil
	case "q":
		m.phase = PhaseMenu
		m.deck = nil
	}
	return m, nil
}

// viewRoundOver shows both hands in full, no concealment, plus the
// outcome in plain words. The help text switches to a bankrupt notice
// once the balance has dropped below minBet, decided purely from
// m.balance at render time, no separate phase or flag needed for it.
func (m Model) viewRoundOver() string {
	help := "[Enter] play again  [Q] menu"
	if m.balance < minBet {
		help = "Out of chips! [Enter] return to the menu"
	}
	return ui.RenderTable(ui.TableState{
		PlayerHand:     m.player.Cards,
		DealerHand:     m.dealer.Cards,
		DealerRevealed: len(m.dealer.Cards),
		PlayerTotal:    m.player.Value(),
		DealerTotal:    m.dealer.Value(),
		Balance:        m.balance,
		Bet:            m.bet,
		Banner:         ui.RenderOutcomeBanner(m.outcome),
		HelpText:       help,
	})
}
