package fakedaemon_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
)

func TestServeRejectsAnUnknownBehaviourFlag(t *testing.T) {
	err := fakedaemon.Serve(serving.ScriptName + serving.ScriptSplit + "nonsense")

	require.ErrorContains(t, err, "unknown behaviour flag")
}
