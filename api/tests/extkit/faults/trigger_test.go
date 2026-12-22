package faults_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/client"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/faults"
	"github.com/stretchr/testify/require"
)

func TestTrigger(t *testing.T) {
	failures := []string{
		faults.FaultTrap,
		faults.FaultLoop,
		faults.FaultMemory,
		faults.FaultFlood,
		faults.FaultGarbageJSON,
		faults.FaultGarbageOversize,
		faults.FaultGarbageIdentifier,
	}
	ctx, sess := crowbar.OpenSession(t)
	for _, fault := range failures {
		t.Run(fault, func(t *testing.T) {
			value, err := faults.Trigger(ctx, sess, fault)
			require.NoError(t, err)
			require.Equal(t, "did-"+fault, value)
		})
	}
}

func TestTriggerRefused(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	_, err := faults.Trigger(ctx, sess, "refused")
	var refused *client.CallError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, "conflict", refused.Code)
}
