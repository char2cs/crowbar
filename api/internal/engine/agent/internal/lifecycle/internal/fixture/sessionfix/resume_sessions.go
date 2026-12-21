package sessionfix

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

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
