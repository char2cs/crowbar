package app

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type reprovisionPorts struct {
	op      *domainoperation.Operation
	retried []newthread.RetryInput
}

func (p *reprovisionPorts) Get(
	_ context.Context,
	_ string,
) (
	*domainoperation.Operation,
	error,
) {
	return p.op, nil
}

func (p *reprovisionPorts) Of(
	_ context.Context,
	_ string,
	_ string,
) (
	newthread.Contributors,
	error,
) {
	return newthread.Contributors{}, nil
}

func (p *reprovisionPorts) Run(
	_ context.Context,
	in newthread.RetryInput,
) (
	agent.Thread,
	error,
) {
	p.retried = append(p.retried, in)
	return agent.Thread{ID: in.Thread}, nil
}

func TestReprovisionAsync_RetryReturnsBeforeTheFlowRuns(t *testing.T) {
	ports := &reprovisionPorts{op: &domainoperation.Operation{
		ID:     "thread-1",
		Action: &call.Action{Values: []byte(`{"folder":"folder-1"}`)},
	}}
	running := &sync.WaitGroup{}
	flow := newthread.NewReprovision(ports, ports, ports)

	err := (&reprovisionAsync{flow: flow, running: running}).Retry(t.Context(), thread.ID("thread-1"))
	running.Wait()

	require.NoError(t, err)
	assert.Equal(t, []newthread.RetryInput{{Thread: "thread-1"}}, ports.retried)
}
