package wrap_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type clockedNet struct {
	clock *manualClock
}

func (net clockedNet) Fetch(
	_ context.Context,
	_ witnet.Request,
) (
	result witabi.Result[witnet.Response, wittypes.Error],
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
			_, err := wrapped.Net.Fetch(ctx, witnet.Request{})
			return err
		},
	)
	require.False(t, charged)
}
