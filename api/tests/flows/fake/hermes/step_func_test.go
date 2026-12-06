package hermesfake_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestAStepWithTheWrongActionFailsTheTurnAndFreesTheSession(t *testing.T) {
	mismatched := script.Script{Steps: []script.Step{{Kind: script.KindText, Action: &script.Sleep{}}}}
	r := newRigFor(t, mismatched)
	session := r.client.create()
	require.Nil(t, errorOf(r.client.submit(session, "go")))

	require.Eventually(t, func() bool {
		return errorOf(r.client.submit(session, "again")) == nil
	}, wait, wait/100)
}
