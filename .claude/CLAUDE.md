# CLAUDE.md

This file gives full context on the project for any future session (Claude Code or myself coming back to the repo later). Read this before touching any code.

## Overview

A blackjack (21) game playable directly in the terminal, with a polished, good looking TUI (Text User Interface), written in Go. This is not a single shot CLI that just prints a result, it is a full screen interactive application, with screens, animations and visual feedback, in the same spirit as tools like `lazygit`, `k9s` or `gh dash`.

Weekend project, built for fun and as a portfolio piece (LinkedIn highlight with a demo gif), following the same pattern as the previous project, `sqlplan` (a Postgres EXPLAIN ANALYZE visualizer in Go). The difference is that `sqlplan` had its complexity concentrated in parsing and data logic, while this project has its complexity concentrated in terminal experience: interactive state, animation and visual polish.

## Architecture reference

The main architecture inspiration is [Balatrust](https://github.com/YannickHerrero/Balatrust), a Balatro clone in Rust using Ratatui. Even though the game and the language are different, the following patterns were identified as applicable and should guide structural decisions:

- Three layer separation: pure game engine (no terminal dependency at all, independently testable), reusable visual components (widgets), and a thin orchestration layer that ties the two together.
- Screen flow modeled as an explicit state machine (menu, game phase, result, etc), not a single block mixing everything.
- Round resolution animated in steps, with the ability to skip the animation via a keypress, so the player is never forced to wait once they already know the outcome.
- Mouse support in addition to keyboard as an extra layer of polish (Bubble Tea supports mouse events natively).
- A "visual polish" checklist as a quality bar: animated elements instead of static values, visual emphasis on important moments (blackjack, bust, win).

## Tech stack

- **Go** as the language.
- **Bubble Tea** (`github.com/charmbracelet/bubbletea`) for the application architecture, following the Model/Update/View pattern (Elm architecture).
- **Lipgloss** (`github.com/charmbracelet/lipgloss`) for styling: colors, borders, padding, layout composition (JoinHorizontal/JoinVertical to lay cards side by side).
- **Bubbles** (`github.com/charmbracelet/bubbles`), consider using pre built components here and there (e.g. spinner), but most of the UI will likely be custom since there is no off the shelf playing card component.
- No external database or network dependencies. Everything runs locally, with no state persisted between runs in v1 (the chip balance resets every run, see scope below).

## Proposed directory structure

```
blackjack-tui/
├── cmd/
│   └── blackjack/
│       └── main.go          # entrypoint, just bootstraps the Bubble Tea program
├── internal/
│   ├── core/                # pure game engine, no bubbletea/lipgloss imports
│   │   ├── deck.go          # Deck struct, shuffle, draw card
│   │   ├── hand.go          # Hand struct, value calculation (Ace as 1 or 11)
│   │   ├── dealer.go        # dealer draw rule (stands on 17, soft 17 handling)
│   │   ├── round.go         # round resolution (win/lose/push/blackjack/bust)
│   │   └── *_test.go        # unit tests covering the rules above
│   ├── ui/                  # reusable visual widgets (Lipgloss)
│   │   ├── card.go          # card rendering (face and back)
│   │   ├── table.go         # table composition (player hand + dealer hand + totals)
│   │   ├── chips.go         # chip balance rendering
│   │   └── theme.go         # color palette, base styles
│   └── app/                 # orchestration: Model, Update, View, screen phases
│       ├── model.go
│       ├── phases.go        # phase enum: Menu, Betting, PlayerTurn, DealerTurn, RoundOver
│       └── update.go
├── go.mod
└── README.md
```

Reasoning for this split: `core/` needs to be testable with plain `go test`, with no need to simulate a terminal. `ui/` needs to be reusable across different screen phases. `app/` is the only layer that knows about Bubble Tea and wires the other two together.

## State machine (phases)

```
Menu -> Betting -> PlayerTurn -> DealerTurn -> RoundOver -> Betting (loop)
                                                          -> Menu (leave the table)
```

- **Menu**: initial screen, start a game or quit.
- **Betting**: player picks a bet amount before the round.
- **PlayerTurn**: cards are dealt, player decides to hit or stand.
- **DealerTurn**: dealer reveals the hole card and draws automatically up to 17 (fixed rule, decide during implementation whether soft 17 stands or draws).
- **RoundOver**: shows the outcome (win, lose, push, natural blackjack, bust), updates the balance, offers to play again.

## v1 scope (in)

- Single deck (56 cards, no multi deck shoe for now), reshuffled every round.
- Hit and stand as the only player actions.
- Dealer with a fixed draw rule (decide during implementation whether it stands or draws on soft 17).
- Natural blackjack (21 with two cards) paying differently from a regular win.
- Player and dealer bust.
- Push (tie).
- Betting and chip balance system, persisted only for the duration of the running process (resets on exit).
- Card dealing animation and dealer hole card reveal animation, skippable via keypress.
- Keyboard as the primary control; mouse as a stretch goal if time allows.

## Out of scope for v1 (v2 backlog)

- Double down.
- Splitting pairs.
- Insurance against dealer blackjack.
- Multiple decks / shoe with card counting.
- Persisting the balance between runs (saving to a file).
- Player profiles or historical stats.

## Sprint plan

1. **Pure game engine**: complete `internal/core` with unit tests (deck, hand, dealer, round resolution). No UI yet.
2. **Bubble Tea skeleton**: Model with the defined phases, navigation between them via keyboard, calling into sprint 1's core. No styling yet, plain text.
3. **Visual rendering**: cards with Lipgloss (borders, suit based color, card back), table layout with player hand, dealer hand and totals. Still static.
4. **Animation and full interaction**: animated card dealing with `tea.Tick`, hole card reveal at the right moment, result banner, skip animation option.
5. **Betting, balance and final polish**: betting screen, chip counter animating up or down on win/loss, final visual tuning, README with a demo gif for publishing.

## Code conventions

- Type and function names in English (standard Go convention).
- `internal/core` must not import anything from `bubbletea` or `lipgloss`, this is a hard rule to keep it testable.
- Any new game rule (double down, split, etc, when v2 comes around) goes into `core` first with a test, only then gets a visual representation.
- `core` tests run with `go test ./...`, no need for an interactive terminal or input mocks.

## Git & commit conventions

- All commit messages, branch names, code comments, and documentation in this repository must be written in English.
- Do not include any AI attribution or co-author trailer in commits (no `Co-authored-by: Claude`, no `Generated with Claude Code`, or any similar line). Commits should look like they were authored solely by me.

## Distribution (same pattern as sqlplan)

Once v1 is closed, follow the same path already used for `sqlplan`: publish on GitHub, evaluate GoReleaser to produce prebuilt binaries, and a README with a gameplay demo gif to serve as a portfolio highlight.

## Definition of done for v1

- One full playable round from start to finish (bet, hit/stand, result, play again) with no crashes.
- `core` tests covering the main rule cases (natural blackjack, bust, push, dealer standing on 17).
- Consistent visuals (colors, borders, alignment) across all screen phases.
- README with install/run instructions and a demo gif.