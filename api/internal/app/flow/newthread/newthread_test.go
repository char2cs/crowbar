package newthread_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type heldThreads struct{}

func (heldThreads) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return agent.Thread{ID: id, State: "ready"}, nil
}

func TestNew(t *testing.T) {
	flows := newthread.New(newthread.Deps{Reader: heldThreads{}})

	got, err := flows.Create.Create(t.Context(), newthread.CreateRequest{ID: "thread-1"})

	require.NoError(t, err)
	assert.Equal(t, "ready", got.State)
	assert.NotNil(t, flows.Start)
	assert.NotNil(t, flows.Fail)
	assert.NotNil(t, flows.Provision)
	assert.NotNil(t, flows.Reprovision)
}
