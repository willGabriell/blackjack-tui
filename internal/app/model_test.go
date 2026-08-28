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
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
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

	if gm.phase != PhaseRoundOver {
		t.Fatalf("phase = %s, want %s (dealer must resolve synchronously on stand)", gm.phase, PhaseRoundOver)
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

	model := tea.Model(m)
	var cmd tea.Cmd
	for i := 0; i < 2; i++ {
		model, cmd = model.Update(key("h"))
		_ = cmd
		if model.(Model).phase == PhaseRoundOver {
			break
		}
	}

	gm := model.(Model)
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
