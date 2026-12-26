package wrap_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witsecret "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/secret"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type clockedSecret struct {
	witsecret.Host
	clock *manualClock
}

func (secret clockedSecret) Get(
	_ context.Context,
	_ string,
) (
	result witabi.Result[*string, wittypes.Error],
	err error,
) {
	secret.clock.Advance(wrappedCallDuration)
	return result, nil
}

func (secret clockedSecret) Set(
	_ context.Context,
	_ string,
	_ string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	secret.clock.Advance(wrappedCallDuration)
	return result, nil
}

func (secret clockedSecret) Delete(
	_ context.Context,
	_ string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	secret.clock.Advance(wrappedCallDuration)
	return result, nil
}

func invokeSecret(
	ctx context.Context,
	secret witsecret.Host,
	call string,
) (
	err error,
) {
	switch call {
	case "get":
		_, err = secret.Get(ctx, "name")
	case "set":
		_, err = secret.Set(ctx, "name", "value")
	default:
		_, err = secret.Delete(ctx, "name")
	}
	return err
}

func TestBudgetSecret(t *testing.T) {
	tests := []wrappedCase{
		{name: "get is blocking", call: "get"},
		{name: "set is blocking", call: "set"},
		{name: "delete is charged", call: "delete", charged: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			verifySecret(t, test)
		})
	}
}

func verifySecret(
	t *testing.T,
	test wrappedCase,
) {
	t.Helper()
	clock := newManualClock()
	charged := runWrapped(
		t,
		clock,
		wit.Imports{Secret: clockedSecret{clock: clock}},
		func(
			ctx context.Context,
			wrapped wit.Imports,
		) error {
			return invokeSecret(ctx, wrapped.Secret, test.call)
		},
	)
	require.Equal(t, test.charged, charged)
}
