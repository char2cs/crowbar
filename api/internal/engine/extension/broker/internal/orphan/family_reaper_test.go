package orphan_test

import (
	"bufio"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

const (
	obeys         = `exec 3>"$1"; echo ready >&3; read line < "$2"`
	ignores       = `trap '' TERM; exec 3>"$1"; echo ready >&3; read line < "$2"`
	apart         = `perl -MPOSIX -e 'POSIX::setsid(); exec "bash", "-c", q{trap "" TERM; exec 3>"$1"; echo ready >&3; read line < "$2"}, "bash", @ARGV' "$1" "$2" & wait`
	leavesOneLeft = `set -m; (exec 3>"$1"; echo ready >&3; read line < "$2") & read line < "$3"`
)

type wallClock struct{}

func (wallClock) Now() time.Time {
	return time.Now()
}

func (wallClock) After(
	delay time.Duration,
) <-chan time.Time {
	return time.After(delay)
}

func (wallClock) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	return time.AfterFunc(delay, fire)
}

type graceless struct {
	wallClock
}

func (graceless) After(
	time.Duration,
) (
	fired <-chan time.Time,
) {
	ready := make(chan time.Time)
	close(ready)
	fired = ready
	return fired
}

type patient struct {
	wallClock
}

func (patient) After(
	time.Duration,
) <-chan time.Time {
	return nil
}

type left struct {
	cmd    *exec.Cmd
	alive  *bufio.Reader
	leader string
}

func pipeAt(
	t *testing.T,
	name string,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), name)
	require.NoError(t, syscall.Mkfifo(path, 0o600))
	return path
}

func running(
	t *testing.T,
	records string,
	script string,
) left {
	t.Helper()
	alive, hold, leader := pipeAt(t, "alive"), pipeAt(t, "hold"), pipeAt(t, "leader")
	cmd := exec.CommandContext(t.Context(), "bash", "-c", script, "bash", alive, hold, leader)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	require.NoError(t, cmd.Start())
	store, err := orphan.NewStore(records)
	require.NoError(t, err)
	require.NoError(t, store.Add(cmd.Process.Pid))
	file, err := os.Open(alive)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		assert.NoError(t, file.Close())
	})
	reader := bufio.NewReader(file)
	_, err = reader.ReadString('\n')
	require.NoError(t, err)
	return left{cmd: cmd, alive: reader, leader: leader}
}

func swept(
	t *testing.T,
	records string,
	sweeper func(string) (orphan.Sweeper, error),
) {
	t.Helper()
	built, err := sweeper(records)
	require.NoError(t, err)
	require.NoError(t, built.Sweep(t.Context()))
}

func familySweeper(
	records string,
) (
	sweeper orphan.Sweeper,
	err error,
) {
	return orphan.NewFamilySweeper(records, time.Minute, patient{}, slog.New(slog.DiscardHandler))
}

func hastySweeper(
	records string,
) (
	sweeper orphan.Sweeper,
	err error,
) {
	return orphan.NewFamilySweeper(records, time.Minute, graceless{}, slog.New(slog.DiscardHandler))
}

func (l left) gone(t *testing.T) {
	t.Helper()
	_, err := io.Copy(io.Discard, l.alive)
	require.NoError(t, err)
}

func TestFamilyReaper_EndsWhatIsStillThere(t *testing.T) {
	tests := []struct {
		name    string
		script  string
		sweeper func(string) (orphan.Sweeper, error)
	}{
		{"a program that ends when asked", obeys, familySweeper},
		{"a program that has to be forced", ignores, hastySweeper},
		{"a child apart that is forced after its parent ended", apart, hastySweeper},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			records := t.TempDir()
			program := running(t, records, tt.script)

			swept(t, records, tt.sweeper)

			program.gone(t)
			entries, err := os.ReadDir(records)
			require.NoError(t, err)
			assert.Empty(t, entries)
		})
	}
}

func TestFamilyReaper_EndsWhatAnEndedLeaderLeft(t *testing.T) {
	records := t.TempDir()
	program := running(t, records, leavesOneLeft)
	require.NoError(t, os.WriteFile(program.leader, []byte("\n"), 0o600))
	require.NoError(t, program.cmd.Wait())

	swept(t, records, familySweeper)

	program.gone(t)
}

func TestFamilyReaper_LeavesAProcessThatOnlySharesTheNumber(t *testing.T) {
	records := t.TempDir()
	program := running(t, records, obeys)
	entries, err := os.ReadDir(records)
	require.NoError(t, err)
	record := filepath.Join(records, entries[0].Name())
	data, err := os.ReadFile(record)
	require.NoError(t, err)
	stale := regexp.MustCompile(`"start":"[^"]*"`).ReplaceAll(data, []byte(`"start":"1"`))
	require.NoError(t, os.WriteFile(record, stale, 0o600))

	swept(t, records, familySweeper)

	assert.NoError(t, program.cmd.Process.Signal(syscall.Signal(0)))
}
