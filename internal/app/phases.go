package app

// Phase identifies which screen of the state machine the model is in.
type Phase int

// The five phases of a round, in their normal flow order.
const (
	PhaseMenu Phase = iota
	PhaseBetting
	PhasePlayerTurn
	PhaseDealerTurn
	PhaseRoundOver
)

var phaseNames = [...]string{
	PhaseMenu:       "Menu",
	PhaseBetting:    "Betting",
	PhasePlayerTurn: "PlayerTurn",
	PhaseDealerTurn: "DealerTurn",
	PhaseRoundOver:  "RoundOver",
}

// String returns the name of the phase, for debug logging and readable
// test failure messages.
func (p Phase) String() string {
	return phaseNames[p]
}
