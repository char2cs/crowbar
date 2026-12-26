package touch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
)

func TestPointerStepsWithoutAShellReportErrNoShell(t *testing.T) {
	require.ErrorIs(t, fakerig.RunWithoutShell(script.Step{RightClick: "row"}), desk.ErrNoShell)
	step := script.Step{Click: &gesture.Click{Target: "row", Button: gesture.ButtonRight}}
	require.ErrorIs(t, fakerig.RunWithoutShell(step), desk.ErrNoShell)
}
