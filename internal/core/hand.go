package core

// Hand is a set of cards held by a player or the dealer.
type Hand struct {
	Cards []Card
}

// AddCard adds a card to the hand.
func (h *Hand) AddCard(c Card) {
	h.Cards = append(h.Cards, c)
}

// value computes the best total for the hand and whether an Ace is still
// counted as 11 in that total.
//
// Every Ace starts counted as 11 and every Ten/Jack/Queen/King is counted
// as 10. While the total is over 21 and at least one Ace is still counted
// as 11, one Ace is downgraded to 1 (total -= 10) and the loop repeats.
func (h *Hand) value() (total int, soft bool) {
	aces := 0
	for _, c := range h.Cards {
		switch {
		case c.Rank == Ace:
			aces++
			total += 11
		case c.Rank >= Ten:
			total += 10
		default:
			total += int(c.Rank)
		}
	}
	for total > 21 && aces > 0 {
		total -= 10
		aces--
	}
	return total, aces > 0
}

// Value returns the best total for the hand, Aces counted as 11 unless
// that would bust the hand.
func (h *Hand) Value() int {
	total, _ := h.value()
	return total
}

// IsSoft reports whether the hand's best total still counts an Ace as 11.
func (h *Hand) IsSoft() bool {
	_, soft := h.value()
	return soft
}

// IsBust reports whether the hand's value exceeds 21.
func (h *Hand) IsBust() bool {
	return h.Value() > 21
}

// IsBlackjack reports whether the hand is a natural blackjack: exactly two
// cards totaling 21. Three or more cards summing to 21 is a plain 21, not
// a blackjack.
func (h *Hand) IsBlackjack() bool {
	return len(h.Cards) == 2 && h.Value() == 21
}
