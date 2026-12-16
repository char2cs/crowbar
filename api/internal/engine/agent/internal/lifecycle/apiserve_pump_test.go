package lifecycle_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

const (
	testWait = 5 * time.Second
	testTick = 5 * time.Millisecond
)

func TestApiservePumpRunReportsALostConnection(t *testing.T) {
	conns := newConns()
	conn := newConn(t)
	conns.Set("r1", conn)
	pump := lifecycle.NewApiservePump(fakeHooks{}, fakeAnswers{}, failingAgents{}, lifecycle.NewConnlossHandler(conns))
	pump.Run(context.Background(), "r1", "codex", conn)
	conns.Drop("r1")
	require.Eventually(t, func() bool {
		return conn.LostReason() == model.AgentExitConnectionLost
	}, testWait, testTick)
}

func TestApiservePumpRefusalKey(t *testing.T) {
	tests := []struct {
		name  string
		event string
		want  string
	}{
		{name: "elicitation declines", event: model.HookElicitation, want: "decline"},
		{name: "permission denies", event: model.HookPermission, want: "deny"},
		{name: "other events deny", event: "other", want: "deny"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, lifecycle.RefusalKeyFor(tc.event))
		})
	}
}
