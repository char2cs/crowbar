package quietwatch_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/quietwatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

type answers struct {
	states []background.State
	err    error
}

func (a *answers) Of(
	context.Context,
	string,
) (
	quiet.Verdict,
	error,
) {
	if a.err != nil {
		return quiet.Verdict{}, a.err
	}
	next := a.states[0]
	a.states = a.states[1:]
	return quiet.Verdict{State: next}, nil
}

type inline struct{}

func (inline) Run(
	ctx context.Context,
	work func(context.Context),
) {
	work(ctx)
}

func TestWatchChanged_TellsOnlyOfAChange(t *testing.T) {
	const (
		working = background.StateWorking
		waiting = background.StateWaiting
		still   = background.StateQuiet
	)
	tests := []struct {
		name  string
		seen  []background.State
		fails error
		want  []background.State
	}{
		{name: "the first look is news", seen: []background.State{still}, want: []background.State{still}},
		{name: "the same again is not", seen: []background.State{working, working, still}, want: []background.State{working, still}},
		{name: "there and back", seen: []background.State{working, waiting, working}, want: []background.State{working, waiting, working}},
		{name: "a chat that cannot be read says nothing", seen: []background.State{working}, fails: errors.New("boom")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := told(&answers{states: tc.seen, err: tc.fails}, len(tc.seen))

			assert.Equal(t, tc.want, got)
		})
	}
}

func told(
	judge quiet.Judge,
	looks int,
) (states []background.State) {
	changes := quietwatch.New(judge, exclusion.NewLocks(), inline{})
	changes.Subscribe(func(
		_ context.Context,
		_ string,
		verdict quiet.Verdict,
	) {
		states = append(states, verdict.State)
	})
	for range looks {
		changes.Changed("t1")
	}
	return states
}

func TestWatchLook_HasToldBeforeItReturns(t *testing.T) {
	judge := &answers{states: []background.State{background.StateWorking}}
	changes := quietwatch.New(judge, exclusion.NewLocks(), nil)
	var told []background.State
	changes.Subscribe(func(
		_ context.Context,
		_ string,
		verdict quiet.Verdict,
	) {
		told = append(told, verdict.State)
	})

	changes.Look(t.Context(), "t1")

	assert.Equal(t, []background.State{background.StateWorking}, told)
}
