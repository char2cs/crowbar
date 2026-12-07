package variant_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestClockAdvanceWithoutAShellReportsErrNoShell(t *testing.T) {
	advance := time.Second
	require.ErrorIs(t, runWithoutShell(t, scenario.Step{ClockAdvance: &advance}), variant.ErrNoShell)
}
