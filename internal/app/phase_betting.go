package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
	"github.com/willGabriell/blackjack-tui/internal/ui"
)

// updateBetting handles input on the betting screen: Up/Down adjust the
// bet within [minBet, balance], Enter commits it and deals, Q returns to
// the menu. Nothing is deducted from balance here, see phase_roundover.go
// for where the payout actually lands.
func (m Model) updateBetting(msg tea.Msg) (tea.Model, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch km.String() {
	case "up":
		if m.bet+betStep <= m.balance {
			m.bet += betStep
		}
	case "down":
		if m.bet-betStep >= minBet {
			m.bet -= betStep
		}
	case "enter":
		if m.bet > m.balance {
			return m, nil // guard: should be unreachable given the clamps above
		}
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

// viewBetting renders the betting screen: current balance, current bet,
// and how to adjust it before dealing.
func (m Model) viewBetting() string {
	return ui.RenderMessageFrame(
		"Place your bet",
		ui.RenderBalance(m.balance)+"\n"+ui.RenderBet(m.bet),
		"[Up/Down] adjust bet  [Enter] deal  [Q] menu",
	)
}
