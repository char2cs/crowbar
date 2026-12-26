package fakerig_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
)

func TestRunWithoutShellRefusesShellSteps(t *testing.T) {
	require.ErrorIs(t, fakerig.RunWithoutShell(script.Step{Key: "k"}), desk.ErrNoShell)
}
