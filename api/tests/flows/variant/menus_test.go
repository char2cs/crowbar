package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestMenuWithoutAShellReportsErrNoShell(t *testing.T) {
	step := scenario.Step{Menu: &scenario.StepMenu{Path: []string{"Crowbar", "Quit Crowbar"}}}
	require.ErrorIs(t, runWithoutShell(t, step), variant.ErrNoShell)
}
