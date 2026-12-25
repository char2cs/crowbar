package provisioning_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/provisioning"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type reprovisionPorts struct {
	op      *domainoperation.Operation
	retried []string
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

func (p *reprovisionPorts) Open(
	_ context.Context,
	_ domainoperation.Kind,
	_ string,
) (
	[]domainoperation.Operation,
	error,
) {
	return nil, nil
}

func (p *reprovisionPorts) Store(
	_ context.Context,
	_ string,
	_ fact.Intent,
) error {
	return nil
}

func (p *reprovisionPorts) BeginAttempt(
	_ context.Context,
	id string,
) (
	idempotency.Key,
	error,
) {
	p.retried = append(p.retried, id)
	return "", nil
}

type reprovisionThreads struct{}

func (reprovisionThreads) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return agent.Thread{ID: id, State: "pending"}, nil
}

func TestReprovisionAsync_RetryReturnsBeforeTheFlowRuns(t *testing.T) {
	ports := &reprovisionPorts{op: &domainoperation.Operation{
		ID:     "thread-1",
		Kind:   domainoperation.ThreadCreate,
		Space:  "space-1",
		State:  domainoperation.Failed,
		Action: &call.Action{Values: []byte(`{"folder":"folder-1"}`)},
	}}
	started := newFlowPorts(t)
	background := provisioning.NewBackground(untracked)
	flow := newthread.New(newthread.Deps{
		Reader:     reprovisionThreads{},
		Editor:     flowEditor{ports: started},
		Settler:    flowSettler{ports: started},
		Operations: ports,
		Progress:   flowProgress{},
		Intents:    ports,
		Folders:    started,
		Footing:    started,
	}).Reprovision

	err := provisioning.NewReprovision(flow, background).Retry(t.Context(), thread.ID("thread-1"))
	background.Wait(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{"thread-1"}, ports.retried)
	assert.Equal(t, []string{"thread-1"}, started.started)
}

func (p *reprovisionPorts) Settle(
	_ context.Context,
	_ string,
	act func(domainoperation.Operation) error,
) error {
	return act(*p.op)
}

func (p *reprovisionPorts) During(
	_ context.Context,
	_ string,
	_ int,
	act func() error,
) error {
	return act()
}
