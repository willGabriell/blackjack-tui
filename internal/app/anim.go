package app

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// cardRevealDelay is the pause between each step of a card animation
// sequence (a single card appearing, a hole card flipping, etc).
const cardRevealDelay = 300 * time.Millisecond

// balanceAnimSteps and balanceStepDelay drive the balance counter
// animation built by buildBalanceAnimSteps. A counting effect reads well
// faster than a card reveal, ten steps at 40ms is 400ms total: quick but
// visible.
const (
	balanceAnimSteps = 10
	balanceStepDelay = 40 * time.Millisecond
)

// animStep is one beat of an animated sequence: a mutation to apply to the
// model, plus how long to wait before applying it.
type animStep struct {
	apply func(m *Model)
	delay time.Duration
}

// animTickMsg fires when one step's delay elapses. It carries the seq it
// was scheduled under so a stale tick from a sequence already skipped or
// replaced can be told apart from a live one.
type animTickMsg struct{ seq int }

// startAnim begins a new animated sequence, replacing any previous one.
// onDone runs once every step has been applied, either by ticking through
// them or by skipAnim short circuiting straight to the end.
func (m *Model) startAnim(steps []animStep, onDone func(m *Model) tea.Cmd) tea.Cmd {
	m.animSeq++
	m.pendingAnim = steps
	m.onAnimDone = onDone
	return m.scheduleNextAnimStep()
}

// scheduleNextAnimStep schedules a tea.Tick for the next pending step, or
// runs the completion callback if there is nothing left to apply.
func (m *Model) scheduleNextAnimStep() tea.Cmd {
	if len(m.pendingAnim) == 0 {
		done := m.onAnimDone
		m.onAnimDone = nil
		if done != nil {
			return done(m)
		}
		return nil
	}
	delay := m.pendingAnim[0].delay
	seq := m.animSeq
	return tea.Tick(delay, func(t time.Time) tea.Msg { return animTickMsg{seq: seq} })
}

// handleAnimTick applies the next pending step if the tick's seq still
// matches the live sequence. A mismatch means the sequence it belonged to
// was already skipped or replaced, so the tick is discarded rather than
// double applying a step.
func (m *Model) handleAnimTick(msg animTickMsg) tea.Cmd {
	if msg.seq != m.animSeq || len(m.pendingAnim) == 0 {
		return nil
	}
	step := m.pendingAnim[0]
	m.pendingAnim = m.pendingAnim[1:]
	step.apply(m)
	return m.scheduleNextAnimStep()
}

// skipAnim immediately applies every remaining step and runs the
// completion callback. Bumping animSeq invalidates any tea.Tick already in
// flight for the sequence being skipped, since a tea.Cmd cannot actually be
// cancelled once scheduled.
func (m *Model) skipAnim() tea.Cmd {
	steps := m.pendingAnim
	m.pendingAnim = nil
	m.animSeq++
	for _, step := range steps {
		step.apply(m)
	}
	done := m.onAnimDone
	m.onAnimDone = nil
	if done != nil {
		return done(m)
	}
	return nil
}

// buildBalanceAnimSteps returns the steps that count the balance from
// from to to, in balanceAnimSteps beats. A zero delta returns nil, there
// is nothing to animate for a push. The last step absorbs whatever the
// delta's integer division by balanceAnimSteps left over, so a delta that
// does not divide evenly still lands exactly on to once every step has
// applied.
func buildBalanceAnimSteps(from, to int) []animStep {
	delta := to - from
	if delta == 0 {
		return nil
	}
	steps := make([]animStep, balanceAnimSteps)
	base := delta / balanceAnimSteps
	remainder := delta % balanceAnimSteps
	running := from
	for i := 0; i < balanceAnimSteps; i++ {
		increment := base
		if i == balanceAnimSteps-1 {
			increment += remainder
		}
		running += increment
		value := running
		steps[i] = animStep{delay: balanceStepDelay, apply: func(m *Model) {
			m.balance = value
		}}
	}
	return steps
}
