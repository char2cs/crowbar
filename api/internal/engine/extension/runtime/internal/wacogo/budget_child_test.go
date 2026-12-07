package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type clockedChild struct {
	ProcessChild
	clock *manualClock
}

func (child clockedChild) Read(
	_ context.Context,
) (
	result Result[*ProcessChunk, Error],
	err error,
) {
	child.clock.Advance(wrappedCallDuration)
	return result, nil
}

func (child clockedChild) Wait(
	_ context.Context,
) (
	result Result[int32, Error],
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
	child ProcessChild,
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
		Imports{Process: clockedProcess{clock: clock}},
		func(
			ctx context.Context,
			wrapped Imports,
		) error {
			return runChild(ctx, wrapped.Process, test.call)
		},
	)
	require.Equal(t, test.charged, charged)
}

func runChild(
	ctx context.Context,
	process Process,
	call string,
) (
	err error,
) {
	started, err := process.Run(ctx, ProcessCommand{})
	if err != nil {
		return err
	}
	return invokeChild(ctx, started.Ok, call)
}
