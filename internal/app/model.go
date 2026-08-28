// Package app orchestrates the terminal UI: the Bubble Tea Model, the
// phase state machine, and per-phase Update/View logic. It is the only
// layer that knows about Bubble Tea, and it must never duplicate rule
// logic that already lives in internal/core.
package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

// Model is the top level Bubble Tea model for the game.
type Model struct {
	phase   Phase
	deck    *core.Deck
	player  *core.Hand
	dealer  *core.Hand
	outcome core.Outcome
	message string // short status line shown at the bottom of the screen
}

// NewModel builds the initial model, starting at the menu with empty hands.
func NewModel() Model {
	return Model{
		phase:  PhaseMenu,
		player: &core.Hand{},
		dealer: &core.Hand{},
	}
}

// newModelWithDeck is a test seam: it builds a model already sitting in
// PhaseBetting with the given deck, so tests can force a specific sequence
// of draws instead of relying on a shuffled deck. Unexported, internal to
// this package's tests only.
func newModelWithDeck(d *core.Deck) Model {
	m := NewModel()
	m.phase = PhaseBetting
	m.deck = d
	return m
}

// Init is the initial command run when the program starts. Nothing needs
// to happen before the menu is shown.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles an incoming message and dispatches it to the current
// phase's handler. Ctrl+C quits from anywhere, regardless of phase, so no
// individual phase file needs to repeat it.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok && km.String() == "ctrl+c" {
		return m, tea.Quit
	}
	switch m.phase {
	case PhaseMenu:
		return m.updateMenu(msg)
	case PhaseBetting:
		return m.updateBetting(msg)
	case PhasePlayerTurn:
		return m.updatePlayerTurn(msg)
	case PhaseDealerTurn:
		return m.updateDealerTurn(msg)
	case PhaseRoundOver:
		return m.updateRoundOver(msg)
	}
	return m, nil
}

// View renders the current phase.
func (m Model) View() string {
	switch m.phase {
	case PhaseMenu:
		return m.viewMenu()
	case PhaseBetting:
		return m.viewBetting()
	case PhasePlayerTurn:
		return m.viewPlayerTurn()
	case PhaseDealerTurn:
		return m.viewDealerTurn()
	case PhaseRoundOver:
		return m.viewRoundOver()
	}
	return ""
}

// outcomeText maps a core.Outcome to a short display string. Presentation
// only, the outcome itself is always decided by core.ResolveRound.
func outcomeText(o core.Outcome) string {
	switch o {
	case core.PlayerBlackjack:
		return "Blackjack!"
	case core.PlayerWin:
		return "You win!"
	case core.DealerWin:
		return "Dealer wins"
	case core.Push:
		return "Push"
	case core.PlayerBust:
		return "Bust"
	case core.DealerBust:
		return "Dealer busts, you win!"
	default:
		return o.String()
	}
}
