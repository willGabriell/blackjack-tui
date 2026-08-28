package core

import "testing"

func TestShouldDealerDraw(t *testing.T) {
	tests := []struct {
		name string
		h    *Hand
		want bool
	}{
		{"stands on hard 17", hand(Card{Rank: Ten}, Card{Rank: Seven}), false},
		{"stands on soft 17", hand(Card{Rank: Ace}, Card{Rank: Six}), false},
		{"draws on 16", hand(Card{Rank: Ten}, Card{Rank: Six}), true},
		{"draws on soft 16", hand(Card{Rank: Ace}, Card{Rank: Five}), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ShouldDealerDraw(tt.h); got != tt.want {
				t.Errorf("ShouldDealerDraw() = %v, want %v (value %d, soft %v)", got, tt.want, tt.h.Value(), tt.h.IsSoft())
			}
		})
	}
}
