package process_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func checkOrphanKilled(
	t *testing.T,
	script string,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, script, newGate(t)))
	chunk, err := proc.Read(context.Background())
	require.NoError(t, err)
	child := strings.TrimSpace(string(chunk.Data))
	_, rec := soleRecord(t, fx.runDir)

	require.NoError(t, newSweeper(t, fx.runDir).Sweep(context.Background()))

	require.Eventually(t, func() bool { return processGone(child) }, waitDeadline, waitInterval)
	require.Eventually(t, func() bool { return processGone(strconv.Itoa(rec.Group)) }, waitDeadline, waitInterval)
	require.Empty(t, recordPaths(t, fx.runDir))
}

func TestSweepKillsOrphanedGroup(t *testing.T) {
	tests := []struct {
		name   string
		script string
	}{
		{name: "leader and descendants", script: `sleep 600 & echo $!; read line < "$1"`},
		{name: "leader ignoring terminate", script: `trap '' TERM; sleep 600 & echo $!; read line < "$1"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkOrphanKilled(t, tt.script) })
	}
}

func TestSweepWithoutRecordsDoesNothing(t *testing.T) {
	require.NoError(t, newSweeper(t, t.TempDir()).Sweep(context.Background()))
}

func TestSweepCancelledStillKillsRecordedGroups(t *testing.T) {
	fx := newFixture(t, testLimits())
	fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	_, rec := soleRecord(t, fx.runDir)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := newSweeper(t, fx.runDir).Sweep(ctx)

	require.ErrorIs(t, err, context.Canceled)
	require.Eventually(t, func() bool { return processGone(strconv.Itoa(rec.Group)) }, waitDeadline, waitInterval)
	require.Empty(t, recordPaths(t, fx.runDir))
}
