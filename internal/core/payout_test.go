package core

import "testing"

func TestPayout(t *testing.T) {
	tests := []struct {
		name    string
		outcome Outcome
		bet     int
		want    int
	}{
		{"blackjack pays 3:2", PlayerBlackjack, 10, 15},
		{"player win pays even money", PlayerWin, 20, 20},
		{"dealer bust pays even money", DealerBust, 20, 20},
		{"dealer win loses the bet", DealerWin, 20, -20},
		{"player bust loses the bet", PlayerBust, 20, -20},
		{"push returns nothing", Push, 20, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Payout(tt.outcome, tt.bet); got != tt.want {
				t.Errorf("Payout(%s, %d) = %d, want %d", tt.outcome, tt.bet, got, tt.want)
			}
		})
	}
}

// TestPayoutBlackjackTruncatesOddBet pins the deliberate truncating
// division: 15*3/2 is 22, not 22.5 rounded up to 23. If this ever starts
// failing because someone "fixed" the rounding, that's a behavior change,
// not a bug fix.
func TestPayoutBlackjackTruncatesOddBet(t *testing.T) {
	if got := Payout(PlayerBlackjack, 15); got != 22 {
		t.Errorf("Payout(PlayerBlackjack, 15) = %d, want 22 (truncated, not 23)", got)
	}
}
