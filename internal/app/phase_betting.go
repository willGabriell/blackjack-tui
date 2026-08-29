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
		m.playerRevealed = 0
		m.dealerRevealed = 0
		m.phase = PhasePlayerTurn
		return m, m.startAnim(m.buildDealSteps(), onDealDone)
	case "q":
		m.phase = PhaseMenu
	}
	return m, nil
}

// buildDealSteps returns the four steps of the initial deal, in real
// dealing order: player, dealer, player, dealer. The fourth step
// deliberately does not bump dealerRevealed, that card is the hole card
// and stays a concealed back until the player stands.
func (m *Model) buildDealSteps() []animStep {
	return []animStep{
		{delay: cardRevealDelay, apply: func(m *Model) {
			c, _ := m.deck.Draw()
			m.player.AddCard(c)
			m.playerRevealed = len(m.player.Cards)
		}},
		{delay: cardRevealDelay, apply: func(m *Model) {
			c, _ := m.deck.Draw()
			m.dealer.AddCard(c)
			m.dealerRevealed = len(m.dealer.Cards)
		}},
		{delay: cardRevealDelay, apply: func(m *Model) {
			c, _ := m.deck.Draw()
			m.player.AddCard(c)
			m.playerRevealed = len(m.player.Cards)
		}},
		{delay: cardRevealDelay, apply: func(m *Model) {
			c, _ := m.deck.Draw()
			m.dealer.AddCard(c)
			// hole card: stays a back, do not bump dealerRevealed
		}},
	}
}

// onDealDone is the deal animation's completion callback: the player
// simply lands in an interactive PhasePlayerTurn once the four steps
// finish, nothing else needs to happen.
func onDealDone(m *Model) tea.Cmd { return nil }

// viewBetting renders the betting placeholder screen.
func (m Model) viewBetting() string {
	return ui.RenderMessageFrame(
		"Place your bet",
		"Betting is not implemented yet, press Enter to deal a round.",
		"[Enter] deal  [Q] quit",
	)
}
