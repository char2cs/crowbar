package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/session/command"
)

func TestExecRun(t *testing.T) {
	var run command.Run = command.ExecRun
	require.NoError(t, run(context.Background(), t.TempDir(), "true"))
	err := run(context.Background(), t.TempDir(), "sh", "-c", "echo boom >&2; exit 3")
	require.ErrorContains(t, err, "boom")
}
