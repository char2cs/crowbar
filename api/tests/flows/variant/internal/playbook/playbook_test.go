package playbook_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
)

func TestJobCarriesTheVariantStepsAndChecks(t *testing.T) {
	steps := []script.Step{{Key: "a"}}
	checks := []script.Check{{Stream: "x"}}
	job := playbook.Job(condition.VariantSteady, steps, checks)
	require.Equal(t, condition.VariantSteady, job.Case.Variant)
	require.Equal(t, kind.SurfaceShell, job.Case.Surface)
	require.Equal(t, steps, job.Scenario.When)
	require.Equal(t, checks, job.Scenario.Then)
	require.Empty(t, job.Scenario.Given)
}
