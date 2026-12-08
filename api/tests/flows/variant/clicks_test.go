package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestClickWithoutAShellReportsErrNoShell(t *testing.T) {
	step := scenario.Step{Click: &scenario.Click{Target: "projects-retry"}}
	require.ErrorIs(t, runWithoutShell(t, step), variant.ErrNoShell)
}
