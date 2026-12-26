package tracking_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type recordingExpiry struct {
	expired []string
}

func (f *recordingExpiry) Expire(
	_ context.Context,
	fact event.Fact,
) error {
	f.expired = append(f.expired, fact.Target)
	return nil
}

func (f *recordingExpiry) Sweep(
	context.Context,
) error {
	return nil
}

func (f *recordingExpiry) Get(
	context.Context,
	string,
) (
	agent.Thread,
	error,
) {
	return agent.Thread{}, nil
}

func TestLapsedFactReachesTheExpiry(t *testing.T) {
	bus, expiry := &fakeBus{}, &recordingExpiry{}
	require.NoError(t, tracking.New(bus, expiry, nil, nil, nil, nil, nil).Start(t.Context()))

	require.NoError(t, bus.handler(t.Context(), event.Fact{Name: event.OperationLapsed, Target: "op1"}))

	assert.Equal(t, []string{"op1"}, expiry.expired)
}
