package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestTrigger(t *testing.T) {
	faults := []string{
		extkit.FaultTrap,
		extkit.FaultLoop,
		extkit.FaultMemory,
		extkit.FaultFlood,
		extkit.FaultGarbageJSON,
		extkit.FaultGarbageOversize,
		extkit.FaultGarbageIdentifier,
	}
	ctx, session := openSession(t)
	for _, fault := range faults {
		t.Run(fault, func(t *testing.T) {
			value, err := session.Trigger(ctx, fault)
			require.NoError(t, err)
			require.Equal(t, "did-"+fault, value)
		})
	}
}

func TestTriggerRefused(t *testing.T) {
	ctx, session := openSession(t)
	_, err := session.Trigger(ctx, "refused")
	var refused *extkit.HarnessCallError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, "conflict", refused.Code)
}
