package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestDragWithoutAShellReportsErrNoShell(t *testing.T) {
	step := scenario.Step{Drag: &scenario.StepDrag{From: "row", To: "tab"}}
	require.ErrorIs(t, runWithoutShell(t, step), variant.ErrNoShell)
}
