package core

// Outcome represents the result of a resolved round.
type Outcome int

// The possible round outcomes.
const (
	PlayerBlackjack Outcome = iota
	PlayerWin
	DealerWin
	Push
	PlayerBust
	DealerBust
)

var outcomeNames = [...]string{
	PlayerBlackjack: "PlayerBlackjack",
	PlayerWin:       "PlayerWin",
	DealerWin:       "DealerWin",
	Push:            "Push",
	PlayerBust:      "PlayerBust",
	DealerBust:      "DealerBust",
}

// String returns the name of the outcome.
func (o Outcome) String() string {
	return outcomeNames[o]
}

// ResolveRound determines the outcome of a finished round from the
// player's and dealer's final hands. Resolution follows this priority
// order:
//
//  1. Player busted -> PlayerBust, regardless of the dealer's hand.
//  2. Both player and dealer have blackjack -> Push, not a double win.
//  3. Player has blackjack (dealer does not) -> PlayerBlackjack.
//  4. Dealer has blackjack (player does not) -> DealerWin.
//  5. Dealer busted -> DealerBust.
//  6. Otherwise compare Value(): higher wins, equal is Push.
func ResolveRound(player, dealer *Hand) Outcome {
	switch {
	case player.IsBust():
		return PlayerBust
	case player.IsBlackjack() && dealer.IsBlackjack():
		return Push
	case player.IsBlackjack():
		return PlayerBlackjack
	case dealer.IsBlackjack():
		return DealerWin
	case dealer.IsBust():
		return DealerBust
	case player.Value() > dealer.Value():
		return PlayerWin
	case player.Value() < dealer.Value():
		return DealerWin
	default:
		return Push
	}
}
