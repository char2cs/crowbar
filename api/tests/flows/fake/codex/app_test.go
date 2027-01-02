package codex_test

import (
	"context"
	"io"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
)

func TestServeEndsWhenInputCloses(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: hang}]\n")
	r.Begin()
	require.NoError(t, r.Finish())
}

func TestServeEndsWhenContextIsCanceled(t *testing.T) {
	plan, err := fake.Parse([]byte("steps: [{do: hang}]\n"))
	require.NoError(t, err)
	server, err := codex.New(plan, port.SystemPacer, port.Sequence("id"), port.NewFileSessions(t.TempDir()), noTools())
	require.NoError(t, err)
	reader, writer := io.Pipe()
	t.Cleanup(func() { _ = writer.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, server.Serve(ctx, reader, io.Discard), context.Canceled)
}
