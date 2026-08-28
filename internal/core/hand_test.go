package core

import "testing"

func hand(cards ...Card) *Hand {
	return &Hand{Cards: cards}
}

func TestHandValue(t *testing.T) {
	tests := []struct {
		name      string
		h         *Hand
		wantValue int
		wantSoft  bool
		wantBust  bool
	}{
		{
			name:      "hard total",
			h:         hand(Card{Rank: Nine}, Card{Rank: Seven}),
			wantValue: 16, wantSoft: false, wantBust: false,
		},
		{
			name:      "soft total",
			h:         hand(Card{Rank: Ace}, Card{Rank: Six}),
			wantValue: 17, wantSoft: true, wantBust: false,
		},
		{
			name:      "two aces",
			h:         hand(Card{Rank: Ace}, Card{Rank: Ace}),
			wantValue: 12, wantSoft: true, wantBust: false,
		},
		{
			name:      "two aces plus a ten",
			h:         hand(Card{Rank: Ace}, Card{Rank: Ace}, Card{Rank: Ten}),
			wantValue: 12, wantSoft: false, wantBust: false,
		},
		{
			name: "four aces plus a two",
			// 11+11+11+11+2 = 46, downgrade three aces (-30) -> 16
			h:         hand(Card{Rank: Ace}, Card{Rank: Ace}, Card{Rank: Ace}, Card{Rank: Ace}, Card{Rank: Two}),
			wantValue: 16, wantSoft: true, wantBust: false,
		},
		{
			name:      "bust",
			h:         hand(Card{Rank: King}, Card{Rank: Queen}, Card{Rank: Two}),
			wantValue: 22, wantSoft: false, wantBust: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.h.Value(); got != tt.wantValue {
				t.Errorf("Value() = %d, want %d", got, tt.wantValue)
			}
			if got := tt.h.IsSoft(); got != tt.wantSoft {
				t.Errorf("IsSoft() = %v, want %v", got, tt.wantSoft)
			}
			if got := tt.h.IsBust(); got != tt.wantBust {
				t.Errorf("IsBust() = %v, want %v", got, tt.wantBust)
			}
		})
	}
}

func TestHandIsBlackjack(t *testing.T) {
	tests := []struct {
		name string
		h    *Hand
		want bool
	}{
		{"two card blackjack", hand(Card{Rank: Ace}, Card{Rank: King}), true},
		{"three card 21 not blackjack", hand(Card{Rank: Seven}, Card{Rank: Seven}, Card{Rank: Seven}), false},
		{"two card non-21", hand(Card{Rank: Ten}, Card{Rank: Nine}), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.h.IsBlackjack(); got != tt.want {
				t.Errorf("IsBlackjack() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHandAddCard(t *testing.T) {
	h := &Hand{}
	h.AddCard(Card{Rank: Ten})
	h.AddCard(Card{Rank: Ace})
	if len(h.Cards) != 2 {
		t.Fatalf("len(Cards) = %d, want 2", len(h.Cards))
	}
	if h.Value() != 21 {
		t.Fatalf("Value() = %d, want 21", h.Value())
	}
}
