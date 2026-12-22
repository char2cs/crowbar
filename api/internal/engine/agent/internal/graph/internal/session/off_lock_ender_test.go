package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
)

type endings struct {
	marked bool
	ended  []string
}

func (e *endings) MarkEnding(
	model.Runner,
	string,
) (
	<-chan struct{},
	bool,
) {
	return nil, e.marked
}

func (e *endings) EndMarked(
	_ context.Context,
	runner model.Runner,
) error {
	e.ended = append(e.ended, runner.ID)
	return nil
}

func (e *endings) Retire(
	context.Context,
	model.Runner,
	string,
) (
	<-chan struct{},
	error,
) {
	return nil, nil
}

func TestOffLockEnder_EndsALiveRunnerInTheBackground(t *testing.T) {
	tests := []struct {
		name   string
		marked bool
		want   []string
	}{
		{name: "a live runner is ended", marked: true, want: []string{"r1"}},
		{name: "an already ending runner is left alone"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ending := &endings{marked: tc.marked}
			background := presence.NewBackground()

			session.NewOffLockEnder(ending, background).EndOffLock(t.Context(), model.Runner{ID: "r1"}, model.AgentExitDisplaced)
			background.Stop()

			assert.Equal(t, tc.want, ending.ended)
		})
	}
}
