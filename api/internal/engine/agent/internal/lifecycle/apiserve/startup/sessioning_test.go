package startup_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/startup"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
)

func TestApiserveSessionEstablishFailureDropsConnection(t *testing.T) {
	conns := startup.NewConns()
	conn := startup.NewFailingConn(t)
	conns.Set("r1", conn)
	live := table.NewTable[runnerexit.Exit]()
	losses := resume.NewLosses(startup.NewFakeLedger(), live, conns)
	_, err := startup.NewSession(conns, losses).Establish(
		context.Background(), conn, "r1", "codex", template.Values{ChatID: "t1", Session: "s1"},
	)
	require.Error(t, err)
	_, ok := conns.Get("r1")
	require.False(t, ok)
}
