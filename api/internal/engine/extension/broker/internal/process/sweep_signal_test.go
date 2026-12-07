package process_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSweepToleratesGroupEndedByTerminate(t *testing.T) {
	fx := newFixture(t, testLimits())
	fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	_, rec := soleRecord(t, fx.runDir)

	require.NoError(t, newSweeper(t, fx.runDir).Sweep(context.Background()))

	require.Eventually(t, func() bool { return processGone(strconv.Itoa(rec.Group)) }, waitDeadline, waitInterval)
}
