package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestRunnersHolds_FollowsTheAnswerDesk(t *testing.T) {
	w := newWorld(t)
	agent.StagesOf(w.agent).Desk.Hold(port.AnswerPrompt{ChoiceID: "ask-1", ChatID: "t1", RunnerID: "r1"})

	assert.True(t, w.agent.Runners().Holds("ask-1"))
	assert.False(t, w.agent.Runners().Holds("ask-2"))
}

func TestRunnersAwait(t *testing.T) {
	tests := []struct {
		name    string
		ctx     func(*testing.T) context.Context
		ask     string
		wantErr error
	}{
		{"an ask nobody holds answers nothing", liveContext, "ask-2", nil},
		{"a cancelled wait is reported", cancelledContext, "ask-1", context.Canceled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			agent.StagesOf(w.agent).Desk.Hold(port.AnswerPrompt{ChoiceID: "ask-1", ChatID: "t1", RunnerID: "r1"})

			stdout, err := w.agent.Runners().Await(tc.ctx(t), tc.ask)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Empty(t, stdout)
		})
	}
}
