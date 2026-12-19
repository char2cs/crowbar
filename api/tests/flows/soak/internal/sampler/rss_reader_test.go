package sampler_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
)

func TestPSReadsTheResidentSetOfARunningProcess(t *testing.T) {
	kib, err := sampler.PS(t.Context(), os.Getpid())

	require.NoError(t, err)
	assert.Positive(t, kib)
}

func TestPSFailsForAProcessThatIsGone(t *testing.T) {
	_, err := sampler.PS(t.Context(), 1<<30)

	require.Error(t, err)
}
