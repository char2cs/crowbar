package fault_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fault"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
)

func TestTrigger(t *testing.T) {
	failures := []string{
		fault.FaultTrap,
		fault.FaultLoop,
		fault.FaultMemory,
		fault.FaultFlood,
		fault.FaultGarbageJSON,
		fault.FaultGarbageOversize,
		fault.FaultGarbageIdentifier,
	}
	ctx, sess := crowbar.OpenSession(t)
	for _, failure := range failures {
		t.Run(failure, func(t *testing.T) {
			value, err := fault.Trigger(ctx, sess, failure)
			require.NoError(t, err)
			require.Equal(t, "did-"+failure, value)
		})
	}
}

func TestTriggerRefused(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	_, err := fault.Trigger(ctx, sess, "refused")
	var refused *client.CallError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, "conflict", refused.Code)
}
