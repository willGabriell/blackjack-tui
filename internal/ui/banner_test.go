package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

// TestRenderOutcomeBannerCoversEveryOutcome asserts every outcome renders
// its expected wording, color coding aside (color is not observable once
// ANSI codes are stripped, so this only checks the text survives).
func TestRenderOutcomeBannerCoversEveryOutcome(t *testing.T) {
	cases := map[core.Outcome]string{
		core.PlayerBlackjack: "Blackjack!",
		core.PlayerWin:       "You win!",
		core.DealerWin:       "Dealer wins",
		core.Push:            "Push",
		core.PlayerBust:      "Bust",
		core.DealerBust:      "Dealer busts, you win!",
	}
	for outcome, want := range cases {
		out := ansi.Strip(RenderOutcomeBanner(outcome))
		if !strings.Contains(out, want) {
			t.Errorf("RenderOutcomeBanner(%s) = %q, want it to contain %q", outcome, out, want)
		}
	}
}
