package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestPointerStepsWithoutAShellReportErrNoShell(t *testing.T) {
	require.ErrorIs(t, runWithoutShell(t, scenario.Step{RightClick: "row"}), variant.ErrNoShell)
	step := scenario.Step{Click: &scenario.Click{Target: "row", Button: scenario.ButtonRight}}
	require.ErrorIs(t, runWithoutShell(t, step), variant.ErrNoShell)
}
