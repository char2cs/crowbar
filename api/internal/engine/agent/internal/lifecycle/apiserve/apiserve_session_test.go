package apiserve_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
)

func TestApiserveSessionEstablishFailureDropsConnection(t *testing.T) {
	conns := connfix.NewConns()
	conn := connfix.NewFailingConn(t)
	conns.Set("r1", conn)
	live := table.NewTable[runlive.RunnerExit]()
	losses := resume.NewLosses(preparefix.NewFakeLedger(), live, conns)
	_, err := apiserve.NewSession(conns, losses).Establish(
		context.Background(), conn, "r1", "codex", template.Values{ChatID: "t1", Session: "s1"},
	)
	require.Error(t, err)
	_, ok := conns.Get("r1")
	require.False(t, ok)
}
