package app

import (
	"slices"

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
		if len(m.pendingAnim) > 0 {
			return m, nil // ignore input while a previous animation is still running
		}
		step := animStep{delay: cardRevealDelay, apply: func(m *Model) {
			c, _ := m.deck.Draw()
			m.player.AddCard(c)
			m.playerRevealed = len(m.player.Cards)
		}}
		return m, m.startAnim([]animStep{step}, onHitResolved)
	case "s":
		if len(m.pendingAnim) > 0 {
			return m, nil
		}
		m.phase = PhaseDealerTurn
		steps := []animStep{
			{delay: cardRevealDelay, apply: func(m *Model) {
				m.dealerRevealed = len(m.dealer.Cards) // reveal the hole card, its own beat
			}},
		}
		sim := core.Hand{Cards: slices.Clone(m.dealer.Cards)}
		for core.ShouldDealerDraw(&sim) {
			c, ok := m.deck.Draw()
			if !ok {
				break
			}
			sim.AddCard(c)
			steps = append(steps, animStep{delay: cardRevealDelay, apply: func(card core.Card) func(m *Model) {
				return func(m *Model) {
					m.dealer.AddCard(card)
					m.dealerRevealed = len(m.dealer.Cards)
				}
			}(c)})
		}
		return m, m.startAnim(steps, onDealerTurnDone)
	}
	return m, nil
}

// onHitResolved is the hit animation's completion callback: a bust
// resolves the round immediately and kicks off the balance counter,
// otherwise the player stays in PhasePlayerTurn waiting for the next key.
func onHitResolved(m *Model) tea.Cmd {
	if m.player.IsBust() {
		m.outcome = core.ResolveRound(m.player, m.dealer)
		m.phase = PhaseRoundOver
		return startBalanceAnim(m)
	}
	return nil
}

// onDealerTurnDone is the dealer sequence's completion callback: resolve
// the round exactly as core.ResolveRound would, just after the animation
// instead of synchronously, then animate the balance to its new value.
func onDealerTurnDone(m *Model) tea.Cmd {
	m.outcome = core.ResolveRound(m.player, m.dealer)
	m.phase = PhaseRoundOver
	return startBalanceAnim(m)
}

// startBalanceAnim kicks off the balance counter animation for the round
// just resolved in m.outcome, using the same startAnim/animStep machinery
// as every other sequence. Safe to call from inside an onAnimDone
// callback: pendingAnim and onAnimDone are already cleared by the time
// this callback runs, so starting a new sequence here is exactly as safe
// as starting one from a key handler.
func startBalanceAnim(m *Model) tea.Cmd {
	target := m.balance + core.Payout(m.outcome, m.bet)
	return m.startAnim(buildBalanceAnimSteps(m.balance, target), nil)
}

// viewPlayerTurn renders the player's full hand and the dealer's hand
// with the hole card concealed: only the cards revealed so far are shown
// face up, concealment itself is handled by ui.RenderHand, this just
// decides how many dealer cards are visible.
func (m Model) viewPlayerTurn() string {
	return ui.RenderTable(ui.TableState{
		PlayerHand:     m.player.Cards,
		DealerHand:     m.dealer.Cards,
		DealerRevealed: m.dealerRevealed,
		PlayerTotal:    m.player.Value(),
		DealerTotal:    0, // concealed: hole card not revealed yet
		Balance:        m.balance,
		Bet:            m.bet,
		Message:        m.message,
		HelpText:       "[H] hit  [S] stand",
	})
}
