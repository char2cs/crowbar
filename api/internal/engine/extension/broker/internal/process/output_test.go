package process_test

import (
	"context"
	"testing"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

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
	require.False(t, got.truncated)
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
}

type truncationCase struct {
	name      string
	script    string
	limit     int
	want      int
	truncated bool
}

func checkTruncation(
	t *testing.T,
	tt truncationCase,
) {
	t.Helper()
	limits := testLimits()
	limits.CallOutput = tt.limit
	fx := newFixture(t, limits)
	proc := fx.run(t, fx.shell(ownerA, tt.script))

	got := collect(t, proc)
	require.Len(t, got.stdout+got.stderr, tt.want)
	require.Equal(t, tt.truncated, got.truncated)
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
}

func TestOutputTruncation(t *testing.T) {
	tests := []truncationCase{
		{name: "past the call limit", script: `head -c 1000 /dev/zero`, limit: 100, want: 100, truncated: true},
		{name: "exactly the call limit", script: `head -c 100 /dev/zero`, limit: 100, want: 100},
		{name: "both streams share the limit", script: `head -c 80 /dev/zero; head -c 80 /dev/zero >&2`, limit: 100, want: 100, truncated: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkTruncation(t, tt) })
	}
}

func TestOutputStreams(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `echo e >&2`))
	chunk, err := proc.Read(context.Background())
	require.NoError(t, err)
	require.Equal(t, brokermodel.Stderr, chunk.Stream)
	require.Equal(t, "e\n", string(chunk.Data))
}
