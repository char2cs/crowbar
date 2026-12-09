package lifecycle_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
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
		return conn.LostReason() == domain.AgentExitConnectionLost
	}, testWait, testTick)
}
