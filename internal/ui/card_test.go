package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

var allSuits = []core.Suit{core.Clubs, core.Diamonds, core.Hearts, core.Spades}

var allRanks = []core.Rank{
	core.Ace, core.Two, core.Three, core.Four, core.Five, core.Six, core.Seven,
	core.Eight, core.Nine, core.Ten, core.Jack, core.Queen, core.King,
}

// TestRenderCardFaceFixedSize asserts every rank/suit combination renders
// to exactly cardWidth by cardHeight, including Ten, whose two-rune label
// is the case most likely to break naive sizing.
func TestRenderCardFaceFixedSize(t *testing.T) {
	for _, s := range allSuits {
		for _, r := range allRanks {
			c := core.Card{Suit: s, Rank: r}
			out := RenderCardFace(c)
			if w := lipgloss.Width(out); w != cardWidth {
				t.Errorf("RenderCardFace(%s): width = %d, want %d", c, w, cardWidth)
			}
			if h := lipgloss.Height(out); h != cardHeight {
				t.Errorf("RenderCardFace(%s): height = %d, want %d", c, h, cardHeight)
			}
		}
	}
}

// TestRenderCardBackFixedSize asserts the card back matches the exact same
// box dimensions as a face, so hands stay aligned regardless of which
// cards are concealed.
func TestRenderCardBackFixedSize(t *testing.T) {
	out := RenderCardBack()
	if w := lipgloss.Width(out); w != cardWidth {
		t.Errorf("RenderCardBack(): width = %d, want %d", w, cardWidth)
	}
	if h := lipgloss.Height(out); h != cardHeight {
		t.Errorf("RenderCardBack(): height = %d, want %d", h, cardHeight)
	}
}

// TestRenderCardBackNeverLeaksRankOrSuit is the concealment guarantee at
// the rendering layer: RenderCardBack takes no core.Card at all, but this
// asserts the output directly rather than trusting that by construction.
func TestRenderCardBackNeverLeaksRankOrSuit(t *testing.T) {
	out := ansi.Strip(RenderCardBack())

	for _, r := range allRanks {
		// Derive the bare rank label ("A", "10", "K", ...) from a real
		// card's String() rather than duplicating the label table here.
		full := core.Card{Suit: core.Clubs, Rank: r}.String()
		label := strings.TrimSuffix(full, string(suitRunes[core.Clubs]))
		if strings.Contains(out, label) {
			t.Errorf("RenderCardBack() contains rank label %q, want none", label)
		}
	}
	for _, r := range suitRunes {
		if strings.ContainsRune(out, r) {
			t.Errorf("RenderCardBack() contains suit rune %q, want none", r)
		}
	}
}
