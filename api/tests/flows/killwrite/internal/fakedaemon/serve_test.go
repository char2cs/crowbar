package fakedaemon_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
)

func TestServeRejectsAnUnknownBehaviourFlag(t *testing.T) {
	err := fakedaemon.Serve(fakedaemon.ScriptName + fakedaemon.ScriptSplit + "nonsense")

	require.ErrorContains(t, err, "unknown behaviour flag")
}
