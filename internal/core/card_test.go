package core

import "testing"

func TestCardString(t *testing.T) {
	tests := []struct {
		name string
		card Card
		want string
	}{
		{"numeric", Card{Suit: Diamonds, Rank: Ten}, "10♦"},
		{"face", Card{Suit: Hearts, Rank: King}, "K♥"},
		{"ace", Card{Suit: Spades, Rank: Ace}, "A♠"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.card.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}
