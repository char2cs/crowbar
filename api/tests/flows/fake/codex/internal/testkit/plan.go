package testkit

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func MustPlan(
	t *testing.T,
	source string,
) script.Script {
	t.Helper()
	plan, err := script.Parse([]byte(source))
	require.NoError(t, err)
	return plan
}
