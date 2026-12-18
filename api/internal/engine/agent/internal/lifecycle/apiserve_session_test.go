package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func TestApiserveSessionEstablishFailureDropsConnection(t *testing.T) {
	conns := newConns()
	conn := newFailingConn(t)
	conns.Set("r1", conn)
	live := table.NewTable[lifecycle.RunnerExit]()
	losses := lifecycle.NewResumeLosses(newFakeLedger(), live, conns)
	_, err := lifecycle.NewApiserveSession(conns, losses).Establish(
		context.Background(), conn, "r1", "codex", template.Ctx{ChatID: "t1", Session: "s1"},
	)
	require.Error(t, err)
	_, ok := conns.Get("r1")
	require.False(t, ok)
}
