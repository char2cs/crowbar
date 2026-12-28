package process_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"

	"github.com/stretchr/testify/require"
)

func TestOutputStreams(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `echo e >&2`))
	chunk, err := proc.Read(context.Background())
	require.NoError(t, err)
	require.Equal(t, stream.Stderr, chunk.Stream)
	require.Equal(t, "e\n", string(chunk.Data))
}

func TestOutputIsHandedOverWhileTheProgramStillRuns(t *testing.T) {
	fx := newFixture(t, process.DefaultLimits())
	proc := fx.run(t, fx.shell(ownerA, `printf first; exec sleep 60`))
	defer proc.Drop()

	chunk, err := proc.Read(context.Background())

	require.NoError(t, err)
	require.Equal(t, "first", string(chunk.Data))
}
