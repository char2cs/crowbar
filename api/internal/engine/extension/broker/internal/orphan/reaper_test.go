package orphan_test

import (
	"bufio"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
)

const (
	sweepGrace   = 50 * time.Millisecond
	waitDeadline = 10 * time.Second
	waitInterval = 5 * time.Millisecond
	holdScript   = `echo ready; read line`
	childScript  = `sleep 600 & echo $!; read line`
	termIgnoring = `trap '' TERM; sleep 600 & echo $!; read line`
)

type leader struct {
	pid     int
	out     string
	done    chan struct{}
	release func()
}

func (l leader) ended() (ended bool) {
	select {
	case <-l.done:
		return true
	default:
		return false
	}
}

func spawn(
	t *testing.T,
	script string,
) (
	proc leader,
) {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "sh", "-c", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	line, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err)
	proc = leader{pid: cmd.Process.Pid, out: strings.TrimSpace(line), done: make(chan struct{}), release: func() { _ = stdin.Close() }}
	go func() {
		_ = cmd.Wait()
		close(proc.done)
	}()
	t.Cleanup(func() {
		_ = syscall.Kill(-proc.pid, syscall.SIGKILL)
		_ = stdin.Close()
		<-proc.done
	})
	return proc
}

func processGone(
	pid string,
) (
	gone bool,
) {
	out, err := exec.CommandContext(context.Background(), "ps", "-o", "stat=", "-p", pid).Output()
	state := strings.TrimSpace(string(out))
	return err != nil || state == "" || strings.HasPrefix(state, "Z")
}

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

func record(
	t *testing.T,
	dir string,
	proc leader,
) {
	t.Helper()
	store, err := orphan.NewStore(dir)
	require.NoError(t, err)
	require.NoError(t, store.Add(proc.pid))
}

func newSweeper(
	t *testing.T,
	dir string,
) (
	sweeper orphan.Sweeper,
) {
	t.Helper()
	sweeper, err := orphan.NewSweeper(dir, sweepGrace, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	return sweeper
}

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
			dir := t.TempDir()
			proc := spawn(t, holdScript)
			record(t, dir, proc)
			path, rec := soleRecord(t, dir)
			tt.tamper(&rec)
			rewriteRecord(t, path, rec)

			require.NoError(t, newSweeper(t, dir).Sweep(context.Background()))

			require.False(t, proc.ended())
			require.Empty(t, recordPaths(t, dir))
		})
	}
}

func TestSweepDeletesRecordOfEndedLeaderWithoutSignal(t *testing.T) {
	dir := t.TempDir()
	proc := spawn(t, holdScript)
	record(t, dir, proc)
	path, rec := soleRecord(t, dir)
	proc.release()
	require.Eventually(t, proc.ended, waitDeadline, waitInterval)

	rewriteRecord(t, path, rec)
	require.NoError(t, newSweeper(t, dir).Sweep(context.Background()))
	require.Empty(t, recordPaths(t, dir))
}

func TestSweepKillsOrphanedGroup(t *testing.T) {
	tests := []struct {
		name   string
		script string
	}{
		{name: "leader and descendants", script: childScript},
		{name: "leader ignoring terminate", script: termIgnoring},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			proc := spawn(t, tt.script)
			record(t, dir, proc)

			require.NoError(t, newSweeper(t, dir).Sweep(context.Background()))

			requireSweptAway(t, dir, proc)
		})
	}
}

func requireSweptAway(
	t *testing.T,
	dir string,
	proc leader,
) {
	t.Helper()
	require.Eventually(t, func() bool { return processGone(proc.out) }, waitDeadline, waitInterval)
	require.Eventually(t, proc.ended, waitDeadline, waitInterval)
	require.Empty(t, recordPaths(t, dir))
}

func TestSweepWithoutRecordsDoesNothing(t *testing.T) {
	require.NoError(t, newSweeper(t, t.TempDir()).Sweep(context.Background()))
}

func TestSweepCreatesMissingDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run", "broker")
	require.NoError(t, newSweeper(t, dir).Sweep(context.Background()))
	require.DirExists(t, dir)
}

func TestSweepCancelledStillKillsRecordedGroups(t *testing.T) {
	dir := t.TempDir()
	proc := spawn(t, holdScript)
	record(t, dir, proc)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := newSweeper(t, dir).Sweep(ctx)

	require.ErrorIs(t, err, context.Canceled)
	require.Eventually(t, proc.ended, waitDeadline, waitInterval)
	require.Empty(t, recordPaths(t, dir))
}

func TestSweepToleratesGroupEndedByTerminate(t *testing.T) {
	dir := t.TempDir()
	proc := spawn(t, holdScript)
	record(t, dir, proc)

	require.NoError(t, newSweeper(t, dir).Sweep(context.Background()))

	require.Eventually(t, proc.ended, waitDeadline, waitInterval)
}
