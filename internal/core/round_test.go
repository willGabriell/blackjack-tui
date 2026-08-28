package core

import "testing"

func TestResolveRound(t *testing.T) {
	tests := []struct {
		name   string
		player *Hand
		dealer *Hand
		want   Outcome
	}{
		{
			name:   "player bust beats even a busted dealer",
			player: hand(Card{Rank: King}, Card{Rank: Queen}, Card{Rank: Five}), // 25, bust
			dealer: hand(Card{Rank: King}, Card{Rank: Queen}, Card{Rank: Five}), // 25, bust
			want:   PlayerBust,
		},
		{
			name:   "player blackjack, dealer does not",
			player: hand(Card{Rank: Ace}, Card{Rank: King}),
			dealer: hand(Card{Rank: Ten}, Card{Rank: Nine}),
			want:   PlayerBlackjack,
		},
		{
			name:   "double blackjack is a push, not a win",
			player: hand(Card{Rank: Ace}, Card{Rank: King}),
			dealer: hand(Card{Rank: Ace}, Card{Rank: Queen}),
			want:   Push,
		},
		{
			name:   "dealer blackjack, player does not",
			player: hand(Card{Rank: Ten}, Card{Rank: Nine}),
			dealer: hand(Card{Rank: Ace}, Card{Rank: King}),
			want:   DealerWin,
		},
		{
			name:   "dealer bust, player did not bust or blackjack",
			player: hand(Card{Rank: Ten}, Card{Rank: Eight}),                    // 18
			dealer: hand(Card{Rank: King}, Card{Rank: Queen}, Card{Rank: Five}), // 25, bust
			want:   DealerBust,
		},
		{
			name:   "player higher value wins",
			player: hand(Card{Rank: Ten}, Card{Rank: Nine}),  // 19
			dealer: hand(Card{Rank: Ten}, Card{Rank: Eight}), // 18
			want:   PlayerWin,
		},
		{
			name:   "dealer higher value wins",
			player: hand(Card{Rank: Ten}, Card{Rank: Eight}), // 18
			dealer: hand(Card{Rank: Ten}, Card{Rank: Nine}),  // 19
			want:   DealerWin,
		},
		{
			name:   "equal non-blackjack totals push",
			player: hand(Card{Rank: Ten}, Card{Rank: Nine}),  // 19
			dealer: hand(Card{Rank: King}, Card{Rank: Nine}), // 19
			want:   Push,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResolveRound(tt.player, tt.dealer); got != tt.want {
				t.Errorf("ResolveRound() = %s, want %s", got, tt.want)
			}
		})
	}
}
