package ui

import "fmt"

// chipsStyle highlights the balance and bet numbers, same accent used for
// win/blackjack highlights elsewhere.
var chipsStyle = TitleStyle

// RenderBalance renders the player's current chip balance. Padded to a
// fixed field width so the frame does not reflow as the number gains or
// loses a digit.
func RenderBalance(balance int) string {
	return chipsStyle.Render(fmt.Sprintf("Balance: %-5d", balance))
}

// RenderBet renders the bet committed to the round in progress, padded to
// the same field width as RenderBalance so the two lines line up.
func RenderBet(bet int) string {
	return chipsStyle.Render(fmt.Sprintf("Bet:     %-5d", bet))
}
