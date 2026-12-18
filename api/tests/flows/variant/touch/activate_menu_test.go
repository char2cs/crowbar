package touch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
)

func TestMenuWithoutAShellReportsErrNoShell(t *testing.T) {
	step := script.Step{Menu: &gesture.StepMenu{Path: []string{"Crowbar", "Quit Crowbar"}}}
	require.ErrorIs(t, double.RunWithoutShell(t, step), desk.ErrNoShell)
}
