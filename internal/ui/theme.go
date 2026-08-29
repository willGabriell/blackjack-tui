// Package ui renders the game as styled terminal output using Lipgloss.
// It depends only on internal/core (for card/hand data), never on
// internal/app: data flows one direction, app calls into ui, ui never
// reaches back.
package ui

import "github.com/charmbracelet/lipgloss"

// Palette. Named colors so nothing downstream hardcodes a hex value.
var (
	ColorFace    = lipgloss.Color("#F5F0E6") // card face background, off white
	ColorRed     = lipgloss.Color("#C1272D") // hearts, diamonds
	ColorBlack   = lipgloss.Color("#1A1A1A") // clubs, spades
	ColorBack    = lipgloss.Color("#2C4A7C") // card back fill
	ColorAccent  = lipgloss.Color("#D4AF37") // win / blackjack highlight, gold
	ColorMuted   = lipgloss.Color("#8A8A8A") // secondary text, help hints
	ColorSuccess = lipgloss.Color("#3C9A5F") // player win / dealer bust, green
	ColorFelt    = lipgloss.Color("#0B3B24") // table felt, fills terminal outside the frame
)

// Shared base styles built on the palette above, reused across theme, card
// and table rendering so every screen looks like one app.
var (
	HelpStyle  = lipgloss.NewStyle().Foreground(ColorMuted)
	TitleStyle = lipgloss.NewStyle().Bold(true).Foreground(ColorAccent)
	TotalStyle = lipgloss.NewStyle().Foreground(ColorFace)
	FrameStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorAccent).
			Padding(1, 3)
)
