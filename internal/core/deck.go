package core

import "math/rand/v2"

// Deck is a stack of playing cards. Single 52 card deck only, no multi
// deck shoe in v1.
type Deck struct {
	cards []Card
}

// NewDeck builds a full 52 card deck, unshuffled, in suit then rank order.
func NewDeck() *Deck {
	cards := make([]Card, 0, 52)
	for suit := Clubs; suit <= Spades; suit++ {
		for rank := Ace; rank <= King; rank++ {
			cards = append(cards, Card{Suit: suit, Rank: rank})
		}
	}
	return &Deck{cards: cards}
}

// Shuffle randomizes the order of the remaining cards in place.
func (d *Deck) Shuffle() {
	rand.Shuffle(len(d.cards), func(i, j int) {
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	})
}

// Draw removes and returns the top card of the deck. The second return
// value is false if the deck is empty, in which case the zero Card is
// returned instead of panicking.
func (d *Deck) Draw() (Card, bool) {
	if len(d.cards) == 0 {
		return Card{}, false
	}
	last := len(d.cards) - 1
	c := d.cards[last]
	d.cards = d.cards[:last]
	return c, true
}

// Remaining returns the number of cards left in the deck.
func (d *Deck) Remaining() int {
	return len(d.cards)
}

// NewDeckOf builds a deck from an explicit ordered slice of cards, drawn
// from the end (last element drawn first). Intended for deterministic
// tests that need to force a specific sequence of draws.
func NewDeckOf(cards []Card) *Deck {
	return &Deck{cards: cards}
}
