package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type clockedNet struct {
	clock *manualClock
}

func (net clockedNet) Fetch(
	_ context.Context,
	_ NetRequest,
) (
	result Result[NetResponse, Error],
	err error,
) {
	net.clock.Advance(wrappedCallDuration)
	return result, nil
}

func TestBudgetNet(t *testing.T) {
	clock := newManualClock()
	charged := runWrapped(
		t,
		clock,
		Imports{Net: clockedNet{clock: clock}},
		func(
			ctx context.Context,
			wrapped Imports,
		) error {
			_, err := wrapped.Net.Fetch(ctx, NetRequest{})
			return err
		},
	)
	require.False(t, charged)
}
