package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

// Fixed card dimensions, border included. "10" is two runes while every
// other rank is one, so the box must never size to content or the row
// shifts the moment a ten shows up.
const (
	cardWidth  = 7
	cardHeight = 5
)

// cardInteriorWidth and cardInteriorHeight are the content area inside the
// border: lipgloss.Width()/Height() size content only, the border adds 2
// to each axis on top of that.
const (
	cardInteriorWidth  = cardWidth - 2
	cardInteriorHeight = cardHeight - 2
)

// suitRunes mirrors core's own suit-to-symbol mapping. core keeps that
// table unexported (it is an internal detail of Card.String()), so ui
// keeps its own small copy rather than parsing symbols back out of
// rendered strings.
var suitRunes = [...]rune{
	core.Clubs:    '♣',
	core.Diamonds: '♦',
	core.Hearts:   '♥',
	core.Spades:   '♠',
}

// suitColor returns the display color for a suit: red for hearts and
// diamonds, black for clubs and spades.
func suitColor(s core.Suit) lipgloss.Color {
	switch s {
	case core.Hearts, core.Diamonds:
		return ColorRed
	default:
		return ColorBlack
	}
}

// cardLine renders one line of a card's interior, padded to the full
// interior width and aligned as requested.
func cardLine(text string, align lipgloss.Position) string {
	return lipgloss.NewStyle().Width(cardInteriorWidth).Align(align).Render(text)
}

// RenderCardFace renders a face-up playing card: rank and suit in the top
// left, the suit symbol centered, rank and suit mirrored in the bottom
// right, inside a bordered box fixed at cardWidth by cardHeight.
func RenderCardFace(c core.Card) string {
	label := c.String()
	suit := string(suitRunes[c.Suit])

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		cardLine(label, lipgloss.Left),
		cardLine(suit, lipgloss.Center),
		cardLine(label, lipgloss.Right),
	)

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorBlack).
		Background(ColorFace).
		Foreground(suitColor(c.Suit)).
		Width(cardInteriorWidth).
		Height(cardInteriorHeight).
		Render(content)
}

// RenderCardBack renders a concealed card: same fixed box, a tiled pattern
// fill, and no rank or suit information whatsoever. It deliberately takes
// no core.Card argument, so it is structurally impossible to leak hidden
// card data through this path.
func RenderCardBack() string {
	pattern := "▒▒▒▒▒"
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		cardLine(pattern, lipgloss.Center),
		cardLine(pattern, lipgloss.Center),
		cardLine(pattern, lipgloss.Center),
	)

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorBlack).
		Background(ColorBack).
		Foreground(ColorFace).
		Width(cardInteriorWidth).
		Height(cardInteriorHeight).
		Render(content)
}
