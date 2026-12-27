package process_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"

	"github.com/stretchr/testify/require"
)

const (
	megabyte   = 1 << 20
	smallChunk = 4 * (32 << 10)
)

func TestOutputBackpressureLosesNothing(t *testing.T) {
	limits := testLimits()
	limits.ChildBuffer = smallChunk
	fx := newFixture(t, limits)
	proc := fx.run(t, fx.shell(ownerA, `head -c 1048576 /dev/zero`))

	got := collect(t, proc)
	require.Len(t, got.stdout, megabyte)
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
}

func TestOutputOfAnySizeArrivesWhole(t *testing.T) {
	fx := newFixture(t, process.DefaultLimits())
	proc := fx.run(t, fx.shell(ownerA, `head -c 20971520 /dev/zero; head -c 20971520 /dev/zero >&2`))

	got := collect(t, proc)
	require.Len(t, got.stdout, 20*megabyte)
	require.Len(t, got.stderr, 20*megabyte)
}

func TestOutputStreams(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `echo e >&2`))
	chunk, err := proc.Read(context.Background())
	require.NoError(t, err)
	require.Equal(t, stream.Stderr, chunk.Stream)
	require.Equal(t, "e\n", string(chunk.Data))
}
