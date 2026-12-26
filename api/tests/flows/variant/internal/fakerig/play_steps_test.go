package fakerig_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
)

func TestPlayStepsRunsTheStepsAgainstTheRig(t *testing.T) {
	r := fakerig.New()
	require.NoError(t, fakerig.PlaySteps(r, []script.Step{{Key: "k"}}))
	require.Contains(t, r.Ops(), "key:k")
}
