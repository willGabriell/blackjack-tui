# blackjack-tui

A blackjack game playable directly in the terminal: a full screen, animated text UI, not a single shot CLI that just prints a result.

![demo](assets/demo.png)

## Install

```sh
go install github.com/willGabriell/blackjack-tui/cmd/blackjack@latest
```

Or clone and run from source:

```sh
git clone https://github.com/willGabriell/blackjack-tui.git
cd blackjack-tui
go run ./cmd/blackjack
```

Requires Go 1.24+.

## Controls

| Screen | Keys |
|---|---|
| Menu | `Enter` start, `Q` quit |
| Betting | `Up`/`Down` adjust bet, `Enter` deal, `Q` menu |
| Player turn | `H` hit, `S` stand |
| Round over | `Enter` play again, `Q` menu |
| Any animation | `Space` skip |
| Anywhere | `Ctrl+C` quit |

## Rules

- Single deck, reshuffled every round.
- Hit and stand only — no double down, split, or insurance yet.
- Dealer stands on any 17, hard or soft.
- Natural blackjack pays 3:2, a regular win pays 1:1.
- Chip balance starts at 500 and resets on every launch (not persisted).
- Running out of chips returns you to the menu with the balance reset.

## Project layout

```
cmd/blackjack/   entrypoint, bootstraps the Bubble Tea program
internal/core/   pure game engine (deck, hand, dealer, round resolution, payout) — no UI imports
internal/ui/     Lipgloss rendering (cards, table, chips, theme)
internal/app/    Bubble Tea Model/Update/View and the phase state machine
```

`internal/core` has no dependency on Bubble Tea or Lipgloss and is tested with
plain `go test`, no terminal required.

## Tech

- Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) (Elm architecture) and [Lipgloss](https://github.com/charmbracelet/lipgloss) for styling.

## Running tests

```sh
go test ./...
```
