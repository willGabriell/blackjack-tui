package app

import (
	"testing"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

// newDealModel builds a model sitting in PhaseBetting with a fixed deck,
// deals it via "enter", and returns the model before any tick is
// processed, so tests can drive the resulting animation by hand.
func newDealModel(t *testing.T) Model {
	t.Helper()
	m := NewModel()
	m.phase = PhaseBetting
	m.deck = core.NewDeckOf([]core.Card{
		{Rank: core.Two},   // drawn 4th: dealer hole card
		{Rank: core.Three}, // drawn 3rd: player
		{Rank: core.Four},  // drawn 2nd: dealer up card
		{Rank: core.Five},  // drawn 1st: player
	})
	got, _ := m.Update(key("enter"))
	return got.(Model)
}

func TestBuildDealStepsTickedThroughRevealsInOrder(t *testing.T) {
	m := newDealModel(t)

	for len(m.pendingAnim) > 0 {
		cmd := m.handleAnimTick(animTickMsg{seq: m.animSeq})
		_ = cmd
	}

	if m.playerRevealed != 2 {
		t.Errorf("playerRevealed = %d, want 2", m.playerRevealed)
	}
	if m.dealerRevealed != 1 {
		t.Errorf("dealerRevealed = %d, want 1 (hole card stays concealed)", m.dealerRevealed)
	}
	if len(m.dealer.Cards) != 2 {
		t.Errorf("dealer has %d cards, want 2", len(m.dealer.Cards))
	}
}

func TestSkipAnimReachesSameStateAsFullyTicked(t *testing.T) {
	m := newDealModel(t)

	m.skipAnim()

	if m.playerRevealed != 2 {
		t.Errorf("playerRevealed = %d, want 2", m.playerRevealed)
	}
	if m.dealerRevealed != 1 {
		t.Errorf("dealerRevealed = %d, want 1", m.dealerRevealed)
	}
	if len(m.pendingAnim) != 0 {
		t.Errorf("pendingAnim has %d steps left, want 0 after skip", len(m.pendingAnim))
	}
}

// TestStaleAnimTickIsDiscarded is the regression test for the double-apply
// bug: a tea.Tick already in flight when skipAnim runs must be ignored
// once it finally arrives, since its seq no longer matches.
func TestStaleAnimTickIsDiscarded(t *testing.T) {
	m := newDealModel(t)
	staleSeq := m.animSeq

	m.skipAnim()
	wantPlayerCards := len(m.player.Cards)
	wantDealerCards := len(m.dealer.Cards)

	cmd := m.handleAnimTick(animTickMsg{seq: staleSeq})

	if cmd != nil {
		t.Error("handleAnimTick with a stale seq should return a nil command")
	}
	if len(m.player.Cards) != wantPlayerCards {
		t.Errorf("player cards changed after stale tick: got %d, want %d", len(m.player.Cards), wantPlayerCards)
	}
	if len(m.dealer.Cards) != wantDealerCards {
		t.Errorf("dealer cards changed after stale tick: got %d, want %d", len(m.dealer.Cards), wantDealerCards)
	}
}

// TestDealerSequenceStepCount stacks a deck so the dealer needs exactly
// two extra draws to reach 17 or more, and checks the "s" handler builds
// exactly three steps (one hole card reveal, two draws), resolving to the
// same outcome core.ResolveRound would compute directly.
func TestDealerSequenceStepCount(t *testing.T) {
	m := NewModel()
	m.phase = PhasePlayerTurn
	// Dealer starts at 7+2=9, needs two draws (9+3=12, 12+5=17) to stand.
	m.deck = core.NewDeckOf([]core.Card{
		{Suit: core.Clubs, Rank: core.Five},
		{Suit: core.Diamonds, Rank: core.Three},
	})
	m.player = &core.Hand{Cards: []core.Card{{Rank: core.King}, {Rank: core.Nine}}}
	m.dealer = &core.Hand{Cards: []core.Card{{Rank: core.Seven}, {Rank: core.Two}}}

	got, _ := m.Update(key("s"))
	gm := got.(Model)

	if len(gm.pendingAnim) != 3 {
		t.Fatalf("pendingAnim has %d steps, want 3 (1 reveal + 2 draws)", len(gm.pendingAnim))
	}

	for len(gm.pendingAnim) > 0 {
		gm.handleAnimTick(animTickMsg{seq: gm.animSeq})
	}

	if core.ShouldDealerDraw(gm.dealer) {
		t.Errorf("dealer should have stopped drawing, value = %d", gm.dealer.Value())
	}
	want := core.ResolveRound(gm.player, gm.dealer)
	if gm.outcome != want {
		t.Errorf("outcome = %s, want %s", gm.outcome, want)
	}
}

func TestBuildBalanceAnimStepsZeroDeltaProducesNoSteps(t *testing.T) {
	if steps := buildBalanceAnimSteps(500, 500); steps != nil {
		t.Errorf("got %d steps for a zero delta, want nil (a push animates nothing)", len(steps))
	}
}

func applyAllSteps(m *Model, steps []animStep) {
	for _, s := range steps {
		s.apply(m)
	}
}

func TestBuildBalanceAnimStepsPositiveDeltaLandsOnTarget(t *testing.T) {
	steps := buildBalanceAnimSteps(500, 530)
	m := &Model{balance: 500}
	applyAllSteps(m, steps)
	if m.balance != 530 {
		t.Errorf("balance = %d, want 530", m.balance)
	}
}

func TestBuildBalanceAnimStepsNegativeDeltaLandsOnTarget(t *testing.T) {
	steps := buildBalanceAnimSteps(500, 470)
	m := &Model{balance: 500}
	applyAllSteps(m, steps)
	if m.balance != 470 {
		t.Errorf("balance = %d, want 470", m.balance)
	}
}

// TestBuildBalanceAnimStepsNonDivisibleDeltaLandsOnTarget covers a delta
// that does not divide evenly by balanceAnimSteps: without the last step
// absorbing the remainder, integer division would leave the displayed
// balance a few chips short of the real value.
func TestBuildBalanceAnimStepsNonDivisibleDeltaLandsOnTarget(t *testing.T) {
	steps := buildBalanceAnimSteps(500, 515) // 15 does not divide evenly by 10
	m := &Model{balance: 500}
	applyAllSteps(m, steps)
	if m.balance != 515 {
		t.Errorf("balance = %d, want 515", m.balance)
	}
}

// TestHitDuringAnimationIsIgnored is the regression test for the input
// guard: pressing "h" while a previous animation is still running must
// not queue up or corrupt pendingAnim.
func TestHitDuringAnimationIsIgnored(t *testing.T) {
	m := newDealModel(t)
	pendingBefore := len(m.pendingAnim)
	playerCardsBefore := len(m.player.Cards)

	got, _ := m.Update(key("h"))
	gm := got.(Model)

	if len(gm.pendingAnim) != pendingBefore {
		t.Errorf("pendingAnim length changed: got %d, want %d", len(gm.pendingAnim), pendingBefore)
	}
	if len(gm.player.Cards) != playerCardsBefore {
		t.Errorf("player cards changed: got %d, want %d", len(gm.player.Cards), playerCardsBefore)
	}
}
