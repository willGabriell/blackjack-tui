// Package core implements the blackjack rule engine: cards, deck, hand
// value, dealer draw rule and round resolution. It has no dependency on
// any terminal or UI library, it is meant to be usable and testable as a
// plain Go package.
package core

// Suit represents a playing card suit.
type Suit int

// The four suits, in an arbitrary but fixed order.
const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// Rank represents a playing card rank. It starts at 1 (Ace) on purpose:
// numeric ranks Two through Ten line up with their pip value. Jack, Queen
// and King are handled as worth 10 in hand value logic, not by reassigning
// their Rank number.
type Rank int

// The thirteen ranks, Ace low in numbering (but high in blackjack value
// logic, see hand.go).
const (
	Ace Rank = iota + 1
	Two
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
)

// Card is a single playing card: a suit and a rank.
type Card struct {
	Suit Suit
	Rank Rank
}

// rankLabels maps a Rank to its display label. Index 0 is unused since
// Rank starts at 1.
var rankLabels = [...]string{
	"", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K",
}

// suitRunes maps a Suit to its display symbol, indexed by Suit's iota order.
var suitRunes = [...]rune{
	Clubs:    '♣',
	Diamonds: '♦',
	Hearts:   '♥',
	Spades:   '♠',
}

// String returns a short display form of the card, e.g. "A♠" or "10♦".
func (c Card) String() string {
	return rankLabels[c.Rank] + string(suitRunes[c.Suit])
}
