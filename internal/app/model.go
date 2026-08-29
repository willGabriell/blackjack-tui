// Package app orchestrates the terminal UI: the Bubble Tea Model, the
// phase state machine, and per-phase Update/View logic. It is the only
// layer that knows about Bubble Tea, and it must never duplicate rule
// logic that already lives in internal/core.
package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

// Betting constants: the balance every session starts with, the smallest
// bet the table accepts, and the increment Up/Down adjusts it by.
const (
	startingBalance = 500
	minBet          = 10
	betStep         = 10
)

// Model is the top level Bubble Tea model for the game.
type Model struct {
	phase   Phase
	deck    *core.Deck
	player  *core.Hand
	dealer  *core.Hand
	outcome core.Outcome
	message string // short status line shown at the bottom of the screen

	balance int // chips the player has, changes once per round at RoundOver
	bet     int // chips committed for the round in progress

	// playerRevealed and dealerRevealed count how many cards of each hand
	// have been animated into view so far, replacing the fixed constants
	// Sprint 3 hardcoded in the view functions.
	playerRevealed int
	dealerRevealed int

	// Animation state driving the step queue in anim.go.
	pendingAnim []animStep
	animSeq     int
	onAnimDone  func(m *Model) tea.Cmd

	// termWidth and termHeight are the current terminal size, reported via
	// tea.WindowSizeMsg. Used to center and frame the rendered content.
	termWidth  int
	termHeight int
}

// NewModel builds the initial model, starting at the menu with empty hands.
func NewModel() Model {
	return Model{
		phase:   PhaseMenu,
		player:  &core.Hand{},
		dealer:  &core.Hand{},
		balance: startingBalance,
		bet:     minBet,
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
	if wm, ok := msg.(tea.WindowSizeMsg); ok {
		m.termWidth = wm.Width
		m.termHeight = wm.Height
		return m, nil
	}
	if t, ok := msg.(animTickMsg); ok {
		cmd := m.handleAnimTick(t)
		return m, cmd
	}
	if km, ok := msg.(tea.KeyMsg); ok && km.String() == " " && len(m.pendingAnim) > 0 {
		cmd := m.skipAnim()
		return m, cmd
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

// View renders the current phase, centered in the terminal window. Each
// phase's content already comes framed (border and padding) from its own
// ui.Render* call, so this only positions it, it does not frame it again.
func (m Model) View() string {
	var content string
	switch m.phase {
	case PhaseMenu:
		content = m.viewMenu()
	case PhaseBetting:
		content = m.viewBetting()
	case PhasePlayerTurn:
		content = m.viewPlayerTurn()
	case PhaseDealerTurn:
		content = m.viewDealerTurn()
	case PhaseRoundOver:
		content = m.viewRoundOver()
	}

	if m.termWidth == 0 || m.termHeight == 0 {
		return ""
	}

	return lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, content)
}
