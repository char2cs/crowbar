package testkit_test

import (
	"os/exec"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
)

func TestProgramRunsFromTheFoundPath(t *testing.T) {
	path := testkit.Program(t, "true")

	require.NoError(t, exec.CommandContext(t.Context(), path).Run())
}
