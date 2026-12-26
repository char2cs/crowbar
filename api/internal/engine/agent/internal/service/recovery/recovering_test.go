package recovery_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecoveringRun_ClearsTheParkedReportOfEveryThread(t *testing.T) {
	steps := &booting{failing: []string{"t1", "t2"}}

	require.NoError(t, newRecovery(steps).Run(t.Context()))

	assert.Equal(t, []string{"t1", "t2"}, steps.restarted)
}
