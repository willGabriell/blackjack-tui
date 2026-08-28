package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

// TestRenderHandConcealsUnrevealedCards asserts that with revealed less
// than len(cards), the hidden card's rank never appears anywhere in the
// rendered output, and the concealed position shows the back pattern.
func TestRenderHandConcealsUnrevealedCards(t *testing.T) {
	hand := []core.Card{
		{Suit: core.Diamonds, Rank: core.Nine},
		{Suit: core.Spades, Rank: core.King}, // hidden, distinctive rank
	}

	out := ansi.Strip(RenderHand(hand, 1))

	if !strings.Contains(out, "9") {
		t.Errorf("RenderHand: revealed card's rank %q missing from output:\n%s", "9", out)
	}
	if !strings.Contains(out, "▒") {
		t.Errorf("RenderHand: expected back pattern for concealed card, got:\n%s", out)
	}
	if strings.Contains(out, "K") {
		t.Errorf("RenderHand: concealed card's rank %q leaked into output:\n%s", "K", out)
	}
	if strings.ContainsRune(out, '♠') {
		t.Errorf("RenderHand: concealed card's suit leaked into output:\n%s", out)
	}
}

// TestRenderHandFullyRevealed asserts every card's rank text is present
// once all cards are revealed.
func TestRenderHandFullyRevealed(t *testing.T) {
	hand := []core.Card{
		{Suit: core.Diamonds, Rank: core.Nine},
		{Suit: core.Spades, Rank: core.King},
	}

	out := ansi.Strip(RenderHand(hand, len(hand)))

	if !strings.Contains(out, "9") {
		t.Errorf("RenderHand: rank %q missing from fully revealed output:\n%s", "9", out)
	}
	if !strings.Contains(out, "K") {
		t.Errorf("RenderHand: rank %q missing from fully revealed output:\n%s", "K", out)
	}
}
