package session

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type FakeRetirer struct {
	Retired []string
}

func (r *FakeRetirer) Retire(
	threadID string,
	runnerID string,
) {
	r.Retired = append(r.Retired, threadID+"/"+runnerID)
}

func (r *FakeRetirer) ForgetTelemetry(
	_ context.Context,
	_ string,
) {
}

func (r *FakeRetirer) ExitRows(
	_ ledger.State,
	_ string,
	_ string,
) (
	[]ledger.Row,
	error,
) {
	return nil, nil
}

type FailingAgents struct{}

func (FailingAgents) HookAgent(
	_ context.Context,
	_ model.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{}, errors.New("no agent")
}

type FakeEnder struct {
	Ended []string
}

func (e *FakeEnder) EndOffLock(
	_ context.Context,
	runner model.Runner,
	cause string,
) {
	e.Ended = append(e.Ended, runner.ID+"/"+cause)
}

func LiveWith(
	t *testing.T,
	runners []model.Runner,
) table.Table[runlive.RunnerExit] {
	t.Helper()
	live := table.NewTable[runlive.RunnerExit]()
	for _, runner := range runners {
		require.NoError(t, live.Add(runner))
	}
	return live
}

type FakeSnapshots struct{}

func (FakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
}
