package liverig_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
)

func TestLiveJobIsASingleRepetitionOfTheSurfaceAndVariant(t *testing.T) {
	job := liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady)
	require.Equal(t, kind.SurfaceAPI, job.Case.Surface)
	require.Equal(t, condition.VariantSteady, job.Case.Variant)
	require.Equal(t, 1, job.Repetition)
}
