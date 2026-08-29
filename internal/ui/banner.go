package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

// outcomeText maps a core.Outcome to a short display string.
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

// outcomeColor returns the color the outcome banner is rendered in: gold
// for a natural blackjack, green for a player win (including a dealer
// bust), red for a player loss, muted for a push.
func outcomeColor(o core.Outcome) lipgloss.Color {
	switch o {
	case core.PlayerBlackjack:
		return ColorAccent
	case core.PlayerWin, core.DealerBust:
		return ColorSuccess
	case core.DealerWin, core.PlayerBust:
		return ColorRed
	default: // Push
		return ColorMuted
	}
}

// RenderOutcomeBanner renders the round outcome as a color coded, bold
// banner line.
func RenderOutcomeBanner(o core.Outcome) string {
	return lipgloss.NewStyle().Bold(true).Foreground(outcomeColor(o)).Render(outcomeText(o))
}
