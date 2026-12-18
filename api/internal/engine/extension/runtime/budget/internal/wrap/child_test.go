package wrap_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type clockedChild struct {
	witprocess.Child
	clock *manualClock
}

func (child clockedChild) Read(
	_ context.Context,
) (
	result witabi.Result[*witprocess.Chunk, wittypes.Error],
	err error,
) {
	child.clock.Advance(wrappedCallDuration)
	return result, nil
}

func (child clockedChild) Wait(
	_ context.Context,
) (
	result witabi.Result[int32, wittypes.Error],
	err error,
) {
	child.clock.Advance(wrappedCallDuration)
	return result, nil
}

func (child clockedChild) Kill(_ context.Context) (err error) {
	child.clock.Advance(wrappedCallDuration)
	return nil
}

func invokeChild(
	ctx context.Context,
	child witprocess.Child,
	call string,
) (
	err error,
) {
	switch call {
	case "read":
		_, err = child.Read(ctx)
	case "wait":
		_, err = child.Wait(ctx)
	default:
		err = child.Kill(ctx)
	}
	return err
}

func TestBudgetChild(t *testing.T) {
	tests := []wrappedCase{
		{name: "read is blocking", call: "read"},
		{name: "wait is blocking", call: "wait"},
		{name: "kill is charged", call: "kill", charged: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			verifyChild(t, test)
		})
	}
}

func verifyChild(
	t *testing.T,
	test wrappedCase,
) {
	t.Helper()
	clock := newManualClock()
	charged := runWrapped(
		t,
		clock,
		wit.Imports{Process: clockedProcess{clock: clock}},
		func(
			ctx context.Context,
			wrapped wit.Imports,
		) error {
			return runChild(ctx, wrapped.Process, test.call)
		},
	)
	require.Equal(t, test.charged, charged)
}

func runChild(
	ctx context.Context,
	process witprocess.Host,
	call string,
) (
	err error,
) {
	started, err := process.Run(ctx, witprocess.Command{})
	if err != nil {
		return err
	}
	return invokeChild(ctx, started.Ok, call)
}
