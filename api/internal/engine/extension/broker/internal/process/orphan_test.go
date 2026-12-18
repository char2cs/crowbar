package process_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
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

const sweepGrace = 50 * time.Millisecond

type storedRecord struct {
	Group int    `json:"group"`
	Start string `json:"start"`
	Boot  string `json:"boot"`
}

func recordPaths(
	t *testing.T,
	dir string,
) (
	paths []string,
) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	require.NoError(t, err)
	return paths
}

func soleRecord(
	t *testing.T,
	dir string,
) (
	path string,
	rec storedRecord,
) {
	t.Helper()
	paths := recordPaths(t, dir)
	require.Len(t, paths, 1)
	data, err := os.ReadFile(paths[0])
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &rec))
	return paths[0], rec
}

func rewriteRecord(
	t *testing.T,
	path string,
	rec storedRecord,
) {
	t.Helper()
	data, err := json.Marshal(rec)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0o600))
}

func newSweeper(
	t *testing.T,
	dir string,
) (
	sweeper *process.Sweeper,
) {
	t.Helper()
	sweeper, err := process.NewSweeper(dir, sweepGrace, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	return sweeper
}

func alive(
	pid int,
) (
	running bool,
) {
	return syscall.Kill(pid, 0) == nil && !processGone(strconv.Itoa(pid))
}

func TestRunRecordsGroupAndRemovesItAtEnd(t *testing.T) {
	fx := newFixture(t, testLimits())
	gate := newGate(t)
	proc := fx.run(t, fx.shell(ownerA, holdScript, gate))

	path, rec := soleRecord(t, fx.runDir)
	require.Equal(t, strconv.Itoa(rec.Group)+".json", filepath.Base(path))
	require.NotEmpty(t, rec.Start)
	require.NotEmpty(t, rec.Boot)
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	openGate(t, gate)
	_, err = proc.Wait(context.Background())
	require.NoError(t, err)
	require.Eventually(t, func() bool { return len(recordPaths(t, fx.runDir)) == 0 }, waitDeadline, waitInterval)
}

func TestSweepDeletesMalformedRecords(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
	}{
		{name: "not json", file: "7.json", content: "{"},
		{name: "reserved group", file: "1.json", content: `{"group":1,"start":"1","boot":"b"}`},
		{name: "own group", file: "0.json", content: `{"group":0,"start":"1","boot":"b"}`},
		{name: "name differs from group", file: "9.json", content: `{"group":8,"start":"1","boot":"b"}`},
		{name: "missing start", file: "6.json", content: `{"group":6,"boot":"b"}`},
		{name: "foreign file", file: "notes.txt", content: "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, tt.file), []byte(tt.content), 0o600))
			require.NoError(t, newSweeper(t, dir).Sweep(context.Background()))
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Empty(t, entries)
		})
	}
}

func TestSweepCreatesMissingDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run", "broker")
	require.NoError(t, newSweeper(t, dir).Sweep(context.Background()))
	require.DirExists(t, dir)
}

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

func TestSweepToleratesGroupEndedByTerminate(t *testing.T) {
	fx := newFixture(t, testLimits())
	fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	_, rec := soleRecord(t, fx.runDir)

	require.NoError(t, newSweeper(t, fx.runDir).Sweep(context.Background()))

	require.Eventually(t, func() bool { return processGone(strconv.Itoa(rec.Group)) }, waitDeadline, waitInterval)
}
