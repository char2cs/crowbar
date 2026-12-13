package app

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type provisionPorts struct {
	submitted []newthread.SubmitInput
	started   []newthread.StartInput
}

func (p *provisionPorts) Of(
	_ context.Context,
	_ string,
	_ string,
) (
	newthread.Contributors,
	error,
) {
	return newthread.Contributors{}, nil
}

func (p *provisionPorts) Run(
	_ context.Context,
	in newthread.SubmitInput,
) (
	newthread.SubmitOutcome,
	error,
) {
	p.submitted = append(p.submitted, in)
	return newthread.SubmitOutcome{Folder: in.Request.Folder}, nil
}

type provisionStarts struct{ ports *provisionPorts }

func (s provisionStarts) Run(
	_ context.Context,
	in newthread.StartInput,
) (
	bool,
	error,
) {
	s.ports.started = append(s.ports.started, in)
	return true, nil
}

type provisionFailures struct{}

func (provisionFailures) Run(
	_ context.Context,
	_ string,
	_ error,
) error {
	return nil
}

func TestProvisionAsync_SubmitReturnsBeforeTheFlowRuns(t *testing.T) {
	ports := &provisionPorts{}
	running := &sync.WaitGroup{}
	flow := newthread.NewProvision(ports, ports, provisionStarts{ports: ports}, provisionFailures{})
	req := newthread.CreateRequest{ID: "thread-1", Space: "space-1", Folder: "folder-1"}

	err := (&provisionAsync{flow: flow, running: running}).Submit(t.Context(), req)
	running.Wait()

	require.NoError(t, err)
	assert.Equal(t, []newthread.StartInput{{Space: "space-1", Thread: "thread-1", Folder: "folder-1"}}, ports.started)
}
