package core

// Payout returns the net change to apply to a balance for a resolved
// outcome given the bet placed on that round: positive for a gain,
// negative for a loss, zero for a push.
//
//   - PlayerBlackjack pays 3:2.
//   - PlayerWin and DealerBust pay even money, 1:1.
//   - DealerWin and PlayerBust lose the bet.
//   - Push returns nothing.
//
// Go's integer division truncates, so an odd bet under PlayerBlackjack
// rounds down: 15*3/2 is 22, not 22.5. That truncation is deliberate, not
// an accident left unhandled, see TestPayoutBlackjackTruncatesOddBet.
func Payout(outcome Outcome, bet int) int {
	switch outcome {
	case PlayerBlackjack:
		return bet * 3 / 2
	case PlayerWin, DealerBust:
		return bet
	case DealerWin, PlayerBust:
		return -bet
	default: // Push
		return 0
	}
}
