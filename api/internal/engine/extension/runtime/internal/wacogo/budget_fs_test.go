package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type clockedFs struct {
	Fs
	clock *manualClock
}

func (fs clockedFs) Read(
	_ context.Context,
	_ string,
	_ uint64,
	_ uint32,
) (
	result Result[[]uint8, Error],
	err error,
) {
	fs.clock.Advance(wrappedCallDuration)
	return result, nil
}

func (fs clockedFs) Write(
	_ context.Context,
	_ string,
	_ []uint8,
) (
	result Result[Unit, Error],
	err error,
) {
	fs.clock.Advance(wrappedCallDuration)
	return result, nil
}

func (fs clockedFs) Mkdir(
	_ context.Context,
	_ string,
) (
	result Result[Unit, Error],
	err error,
) {
	fs.clock.Advance(wrappedCallDuration)
	return result, nil
}

func invokeFs(
	ctx context.Context,
	fs Fs,
	call string,
) (
	err error,
) {
	switch call {
	case "read":
		_, err = fs.Read(ctx, "path", 0, 1)
	case "write":
		_, err = fs.Write(ctx, "path", nil)
	default:
		_, err = fs.Mkdir(ctx, "path")
	}
	return err
}

func TestBudgetFs(t *testing.T) {
	tests := []wrappedCase{
		{name: "read is blocking", call: "read"},
		{name: "write is blocking", call: "write"},
		{name: "mkdir is charged", call: "mkdir", charged: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			verifyFs(t, test)
		})
	}
}

func verifyFs(
	t *testing.T,
	test wrappedCase,
) {
	t.Helper()
	clock := newManualClock()
	charged := runWrapped(
		t,
		clock,
		Imports{Fs: clockedFs{clock: clock}},
		func(
			ctx context.Context,
			wrapped Imports,
		) error {
			return invokeFs(ctx, wrapped.Fs, test.call)
		},
	)
	require.Equal(t, test.charged, charged)
}
