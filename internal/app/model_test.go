package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
}

// drainAnim ticks a model's pending animation through to completion,
// simulating what tea.Tick would deliver over time, and returns the final
// model. Test helper only, used wherever a test needs the end state of an
// animated sequence without waiting on a real timer.
func drainAnim(t *testing.T, m Model) Model {
	t.Helper()
	for len(m.pendingAnim) > 0 {
		got, _ := m.Update(animTickMsg{seq: m.animSeq})
		m = got.(Model)
	}
	return m
}

func TestPhaseStringCoversEveryValue(t *testing.T) {
	phases := []Phase{PhaseMenu, PhaseBetting, PhasePlayerTurn, PhaseDealerTurn, PhaseRoundOver}
	for _, p := range phases {
		if p.String() == "" {
			t.Errorf("Phase(%d).String() is empty", int(p))
		}
	}
}

func TestMenuEnterMovesToBetting(t *testing.T) {
	m := NewModel()
	got, _ := m.Update(key("enter"))
	if got.(Model).phase != PhaseBetting {
		t.Fatalf("phase = %s, want %s", got.(Model).phase, PhaseBetting)
	}
}

func TestMenuQuitsReturnsQuitCommand(t *testing.T) {
	m := NewModel()
	_, cmd := m.Update(key("q"))
	if cmd == nil {
		t.Fatal("expected a non-nil command from q on menu")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg, got %T", cmd())
	}
}

func TestBettingEnterDealsTwoCardsEach(t *testing.T) {
	m := NewModel()
	m.phase = PhaseBetting
	m.deck = core.NewDeck()
	m.deck.Shuffle()

	got, _ := m.Update(key("enter"))
	gm := got.(Model)

	if gm.phase != PhasePlayerTurn {
		t.Fatalf("phase = %s, want %s", gm.phase, PhasePlayerTurn)
	}
	if len(gm.pendingAnim) != 4 {
		t.Fatalf("pendingAnim has %d steps, want 4 (deal animation)", len(gm.pendingAnim))
	}

	gm = drainAnim(t, gm)

	if len(gm.player.Cards) != 2 {
		t.Errorf("player has %d cards, want 2", len(gm.player.Cards))
	}
	if len(gm.dealer.Cards) != 2 {
		t.Errorf("dealer has %d cards, want 2", len(gm.dealer.Cards))
	}
}

func TestPlayerTurnStandMovesToRoundOver(t *testing.T) {
	m := NewModel()
	m.phase = PhasePlayerTurn
	m.deck = core.NewDeckOf([]core.Card{
		{Suit: core.Clubs, Rank: core.Nine}, // dealer's next draw, if any
	})
	m.player = &core.Hand{Cards: []core.Card{{Rank: core.King}, {Rank: core.Nine}}}
	m.dealer = &core.Hand{Cards: []core.Card{{Rank: core.Seven}, {Rank: core.Nine}}}

	got, _ := m.Update(key("s"))
	gm := got.(Model)

	if gm.phase != PhaseDealerTurn {
		t.Fatalf("phase = %s, want %s immediately after standing", gm.phase, PhaseDealerTurn)
	}

	gm = drainAnim(t, gm)

	if gm.phase != PhaseRoundOver {
		t.Fatalf("phase = %s, want %s once the dealer animation finishes", gm.phase, PhaseRoundOver)
	}
	if len(gm.dealer.Cards) == 0 {
		t.Error("dealer hand unexpectedly empty after resolution")
	}
	if gm.outcome != core.ResolveRound(gm.player, gm.dealer) {
		t.Errorf("outcome not set to the resolved result")
	}
}

func TestPlayerTurnForcedBustLandsOnRoundOver(t *testing.T) {
	m := NewModel()
	m.phase = PhasePlayerTurn
	// Stacked deck of tens, drawn from the end: two hits on a 10+9 hand bust.
	m.deck = core.NewDeckOf([]core.Card{
		{Suit: core.Clubs, Rank: core.Ten},
		{Suit: core.Diamonds, Rank: core.Ten},
	})
	m.player = &core.Hand{Cards: []core.Card{{Rank: core.Nine}, {Rank: core.Ten}}}
	m.dealer = &core.Hand{Cards: []core.Card{{Rank: core.Seven}, {Rank: core.Six}}}

	gm := m
	for i := 0; i < 2; i++ {
		got, _ := gm.Update(key("h"))
		gm = drainAnim(t, got.(Model))
		if gm.phase == PhaseRoundOver {
			break
		}
	}
	if gm.phase != PhaseRoundOver {
		t.Fatalf("phase = %s, want %s after forced bust", gm.phase, PhaseRoundOver)
	}
	if gm.outcome != core.PlayerBust {
		t.Errorf("outcome = %s, want %s", gm.outcome, core.PlayerBust)
	}
	if !gm.player.IsBust() {
		t.Error("player hand is not actually bust")
	}
}

func TestRoundOverEnterResetsHandsAndReturnsToBetting(t *testing.T) {
	m := NewModel()
	m.phase = PhaseRoundOver
	m.player = &core.Hand{Cards: []core.Card{{Rank: core.King}, {Rank: core.Nine}}}
	m.dealer = &core.Hand{Cards: []core.Card{{Rank: core.Seven}, {Rank: core.Nine}}}

	got, _ := m.Update(key("enter"))
	gm := got.(Model)

	if gm.phase != PhaseBetting {
		t.Fatalf("phase = %s, want %s", gm.phase, PhaseBetting)
	}
	if len(gm.player.Cards) != 0 || len(gm.dealer.Cards) != 0 {
		t.Error("hands were not reset to empty")
	}
}

func TestRoundOverQuitsToMenu(t *testing.T) {
	m := NewModel()
	m.phase = PhaseRoundOver
	m.player = &core.Hand{}
	m.dealer = &core.Hand{}

	got, _ := m.Update(key("q"))
	if got.(Model).phase != PhaseMenu {
		t.Fatalf("phase = %s, want %s", got.(Model).phase, PhaseMenu)
	}
}

func TestNewModelWithDeckStartsAtBetting(t *testing.T) {
	d := core.NewDeckOf([]core.Card{{Rank: core.Ace}})
	m := newModelWithDeck(d)
	if m.phase != PhaseBetting {
		t.Fatalf("phase = %s, want %s", m.phase, PhaseBetting)
	}
	if m.deck.Remaining() != 1 {
		t.Fatalf("deck remaining = %d, want 1", m.deck.Remaining())
	}
}

func TestBettingUpDoesNotExceedBalance(t *testing.T) {
	m := NewModel()
	m.phase = PhaseBetting
	m.balance = 15 // less than bet+betStep (10+10=20)

	got, _ := m.Update(key("up"))
	if got.(Model).bet != minBet {
		t.Fatalf("bet = %d, want unchanged %d, balance too low to raise", got.(Model).bet, minBet)
	}
}

func TestBettingDownDoesNotGoBelowMinBet(t *testing.T) {
	m := NewModel()
	m.phase = PhaseBetting
	m.bet = minBet

	got, _ := m.Update(key("down"))
	if got.(Model).bet != minBet {
		t.Fatalf("bet = %d, want unchanged %d, already at the floor", got.(Model).bet, minBet)
	}
}

func TestBettingUpRaisesWithinBalance(t *testing.T) {
	m := NewModel()
	m.phase = PhaseBetting

	got, _ := m.Update(key("up"))
	if want := minBet + betStep; got.(Model).bet != want {
		t.Fatalf("bet = %d, want %d", got.(Model).bet, want)
	}
}

func TestBettingEnterWithValidBetStartsDealAnimation(t *testing.T) {
	m := NewModel()
	m.phase = PhaseBetting
	m.deck = core.NewDeck()
	m.deck.Shuffle()

	got, _ := m.Update(key("enter"))
	gm := got.(Model)

	if gm.phase != PhasePlayerTurn {
		t.Fatalf("phase = %s, want %s", gm.phase, PhasePlayerTurn)
	}
	if len(gm.pendingAnim) != 4 {
		t.Fatalf("pendingAnim has %d steps, want 4 (deal animation)", len(gm.pendingAnim))
	}
}

// TestForcedBustAppliesPayoutToBalance drives a round to a forced bust and
// checks the balance lands on exactly startingBalance-bet once the
// balance animation finishes, wiring core.Payout through onHitResolved.
func TestForcedBustAppliesPayoutToBalance(t *testing.T) {
	m := NewModel()
	m.phase = PhasePlayerTurn
	m.bet = 50
	m.deck = core.NewDeckOf([]core.Card{
		{Suit: core.Clubs, Rank: core.Ten},
	})
	m.player = &core.Hand{Cards: []core.Card{{Rank: core.Nine}, {Rank: core.Ten}}}
	m.dealer = &core.Hand{Cards: []core.Card{{Rank: core.Seven}, {Rank: core.Six}}}

	got, _ := m.Update(key("h"))
	gm := drainAnim(t, got.(Model)) // card reveal step
	gm = drainAnim(t, gm)           // balance counter, started from onHitResolved

	if gm.phase != PhaseRoundOver {
		t.Fatalf("phase = %s, want %s", gm.phase, PhaseRoundOver)
	}
	want := startingBalance - 50
	if gm.balance != want {
		t.Errorf("balance = %d, want %d", gm.balance, want)
	}
}

// TestBankruptRoundOverReturnsToMenuWithResetBalance is the bankrupt path
// test: a balance below minBet at RoundOver sends the player to the menu
// with the balance and bet reset instead of back to Betting.
func TestBankruptRoundOverReturnsToMenuWithResetBalance(t *testing.T) {
	m := NewModel()
	m.phase = PhaseRoundOver
	m.balance = 5 // below minBet
	m.player = &core.Hand{Cards: []core.Card{{Rank: core.King}, {Rank: core.Nine}}}
	m.dealer = &core.Hand{Cards: []core.Card{{Rank: core.Seven}, {Rank: core.Nine}}}

	got, _ := m.Update(key("enter"))
	gm := got.(Model)

	if gm.phase != PhaseMenu {
		t.Fatalf("phase = %s, want %s", gm.phase, PhaseMenu)
	}
	if gm.balance != startingBalance {
		t.Errorf("balance = %d, want reset to %d", gm.balance, startingBalance)
	}
	if gm.bet != minBet {
		t.Errorf("bet = %d, want reset to %d", gm.bet, minBet)
	}
}

func TestCtrlCQuitsFromAnyPhase(t *testing.T) {
	phases := []Phase{PhaseMenu, PhaseBetting, PhasePlayerTurn, PhaseDealerTurn, PhaseRoundOver}
	for _, p := range phases {
		m := NewModel()
		m.phase = p
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		if cmd == nil {
			t.Errorf("phase %s: expected quit command on ctrl+c", p)
			continue
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("phase %s: expected tea.QuitMsg, got %T", p, cmd())
		}
	}
}
