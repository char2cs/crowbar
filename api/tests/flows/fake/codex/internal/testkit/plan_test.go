package testkit_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestMustPlan(t *testing.T) {
	plan := testkit.MustPlan(t, "steps: [{do: text, text: hi}]\n")
	require.Len(t, plan.Steps, 1)
}
