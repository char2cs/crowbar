package wrap_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type clockedNet struct {
	clock *manualClock
}

func (net clockedNet) Fetch(
	_ context.Context,
	_ wit.NetRequest,
) (
	result wit.Result[wit.NetResponse, wit.Error],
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
		wit.Imports{Net: clockedNet{clock: clock}},
		func(
			ctx context.Context,
			wrapped wit.Imports,
		) error {
			_, err := wrapped.Net.Fetch(ctx, wit.NetRequest{})
			return err
		},
	)
	require.False(t, charged)
}
