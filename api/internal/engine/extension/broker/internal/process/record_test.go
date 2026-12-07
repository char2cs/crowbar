package process_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSweepSignalsOnlyGroupsWhoseIdentityMatches(t *testing.T) {
	tests := []struct {
		name   string
		tamper func(rec *storedRecord)
	}{
		{name: "other boot", tamper: func(rec *storedRecord) { rec.Boot = "another-boot" }},
		{name: "other leader start", tamper: func(rec *storedRecord) { rec.Start += "1" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t, testLimits())
			gate := newGate(t)
			fx.run(t, fx.shell(ownerA, holdScript, gate))
			path, rec := soleRecord(t, fx.runDir)
			tt.tamper(&rec)
			rewriteRecord(t, path, rec)
			group := rec.Group

			require.NoError(t, newSweeper(t, fx.runDir).Sweep(context.Background()))

			require.True(t, alive(group))
			require.Empty(t, recordPaths(t, fx.runDir))
			openGate(t, gate)
		})
	}
}

func TestSweepDeletesRecordOfEndedLeaderWithoutSignal(t *testing.T) {
	fx := newFixture(t, testLimits())
	gate := newGate(t)
	proc := fx.run(t, fx.shell(ownerA, holdScript, gate))
	path, rec := soleRecord(t, fx.runDir)
	openGate(t, gate)
	_, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Eventually(t, func() bool { return len(recordPaths(t, fx.runDir)) == 0 }, waitDeadline, waitInterval)

	rewriteRecord(t, path, rec)
	require.NoError(t, newSweeper(t, fx.runDir).Sweep(context.Background()))
	require.Empty(t, recordPaths(t, fx.runDir))
}
