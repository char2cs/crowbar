package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func TestMustPlan(t *testing.T) {
	plan := testkit.MustPlan(t, "steps: [{do: text, text: hi}]\n")
	require.Len(t, plan.Steps, 1)
}
