package testkit

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

func MustPlan(
	t *testing.T,
	source string,
) fake.Script {
	t.Helper()
	plan, err := fake.Parse([]byte(source))
	require.NoError(t, err)
	return plan
}
