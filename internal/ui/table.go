package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/willGabriell/blackjack-tui/internal/core"
)

// TableState is everything RenderTable needs to draw one frame of the
// live table. It carries no phase awareness: the caller decides how many
// dealer cards are revealed and what total (if any) is safe to show, this
// type just renders what it is given.
type TableState struct {
	PlayerHand     []core.Card
	DealerHand     []core.Card
	DealerRevealed int
	PlayerTotal    int
	DealerTotal    int // 0 means conceal: render "?" instead of a number
	Balance        int
	Bet            int
	Message        string
	Banner         string // pre-styled outcome banner (see RenderOutcomeBanner), takes priority over Message
	HelpText       string
}

// RenderHand renders cards[:revealed] as face-up cards and pads the
// remainder as concealed backs, joined left to right. revealed is clamped
// to a valid range so a bad caller cannot panic; this function has no
// phase awareness, it draws exactly what it is told to draw.
func RenderHand(cards []core.Card, revealed int) string {
	if revealed < 0 {
		revealed = 0
	}
	if revealed > len(cards) {
		revealed = len(cards)
	}

	// An empty hand still reserves a card's height, so the row a hand's
	// first card lands in does not jump the frame's height the instant it
	// is dealt.
	if len(cards) == 0 {
		return strings.Repeat("\n", cardHeight-1)
	}

	faces := make([]string, len(cards))
	for i, c := range cards {
		if i < revealed {
			faces[i] = RenderCardFace(c)
		} else {
			faces[i] = RenderCardBack()
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, faces...)
}

// RenderTable lays out the full live table: dealer's row and total,
// a divider, the player's row and total (always fully revealed), the
// status message, and the help text, all on a felt background.
func RenderTable(m TableState) string {
	dealerHand := RenderHand(m.DealerHand, m.DealerRevealed)
	playerHand := RenderHand(m.PlayerHand, len(m.PlayerHand))

	dealerTotal := "Dealer: ?"
	if m.DealerTotal != 0 {
		dealerTotal = fmt.Sprintf("Dealer: %d", m.DealerTotal)
	}
	playerTotal := fmt.Sprintf("You: %d", m.PlayerTotal)

	width := lipgloss.Width(dealerHand)
	if w := lipgloss.Width(playerHand); w > width {
		width = w
	}

	rows := []string{
		dealerHand,
		TotalStyle.Render(dealerTotal),
		HelpStyle.Render(strings.Repeat("─", width)),
		playerHand,
		TotalStyle.Render(playerTotal),
	}
	// Bet is never legitimately 0 once a round is underway (minBet is
	// enforced in the betting phase), so its presence rather than
	// Balance's is what marks a state that actually has stakes to show.
	if m.Bet != 0 {
		rows = append(rows, RenderBalance(m.Balance)+"  "+RenderBet(m.Bet))
	}
	switch {
	case m.Banner != "":
		rows = append(rows, m.Banner)
	case m.Message != "":
		rows = append(rows, TitleStyle.Render(m.Message))
	}
	if m.HelpText != "" {
		rows = append(rows, HelpStyle.Render(m.HelpText))
	}

	return frame(lipgloss.JoinVertical(lipgloss.Left, rows...))
}

// RenderMenu renders the menu screen frame: title plus a help line, on
// the same felt background every other screen uses.
func RenderMenu(help string) string {
	body := lipgloss.JoinVertical(
		lipgloss.Left,
		TitleStyle.Render("Blackjack"),
		"",
		HelpStyle.Render(help),
	)
	return frame(body)
}

// RenderMessageFrame renders a titled message screen: used by Betting and
// Round Over so every non-table screen shares the same frame treatment
// (felt background, padding, title style) as the live table.
func RenderMessageFrame(title, body, help string) string {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		TitleStyle.Render(title),
		"",
		body,
		"",
		HelpStyle.Render(help),
	)
	return frame(content)
}

// minFrameWidth is a floor on the frame's content width, sized for a ten
// card hand (the widest a hand realistically gets before busting). Without
// it, the box visibly grows wider on every card dealt or hit, since each
// one becomes the new widest line.
// ponytail: fixed 10 card ceiling; raise it if hands routinely run longer.
const minFrameWidth = 10 * cardWidth

// frame wraps body in the shared frame style, padding every line out to
// the width of the widest one, or minFrameWidth, whichever is larger, so
// shorter lines (e.g. "You: 17" under a two card row) stay left-aligned to
// the same right edge as the rest of the block, on the terminal's own
// background.
//
// Padding is done by hand with plain spaces rather than via Style.Width():
// body is already a composite of nested bordered boxes carrying their own
// ANSI codes (card faces, card backs), and asking Lipgloss to enforce a
// width on that pre-rendered block runs it through the word-wrap engine,
// which does not treat those embedded box-drawing/ANSI sequences safely
// and mangles the borders instead of just padding lines.
func frame(body string) string {
	lines := strings.Split(body, "\n")

	width := minFrameWidth
	for _, l := range lines {
		if w := lipgloss.Width(l); w > width {
			width = w
		}
	}
	for i, l := range lines {
		if pad := width - lipgloss.Width(l); pad > 0 {
			lines[i] = l + strings.Repeat(" ", pad)
		}
	}

	return FrameStyle.Render(strings.Join(lines, "\n"))
}
