package process_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	ownerA        = domain.ExtensionID("ext-a")
	ownerB        = domain.ExtensionID("ext-b")
	shortGrace    = 50 * time.Millisecond
	queueDeadline = 30 * time.Millisecond
	waitDeadline  = 10 * time.Second
	waitInterval  = 5 * time.Millisecond
	holdScript    = `read line < "$1"`
	readyHold     = `trap '' TERM; echo ready; read line < "$1"`
	inheritedPair = "KEEP=1"
)

type recordHandler struct {
	records chan slog.Record
}

func (h recordHandler) Enabled(
	context.Context,
	slog.Level,
) (
	enabled bool,
) {
	return true
}

func (h recordHandler) Handle(
	_ context.Context,
	record slog.Record,
) (
	err error,
) {
	h.records <- record
	return nil
}

func (h recordHandler) WithAttrs(
	[]slog.Attr,
) (
	handler slog.Handler,
) {
	return h
}

func (h recordHandler) WithGroup(
	string,
) (
	handler slog.Handler,
) {
	return h
}

type fixture struct {
	runner  *process.Runner
	dir     string
	runDir  string
	records chan slog.Record
}

func testLimits() (limits brokermodel.Limits) {
	limits = process.DefaultLimits()
	limits.Grace = shortGrace
	limits.DrainWait = shortGrace
	return limits
}

func newFixture(
	t *testing.T,
	limits brokermodel.Limits,
	env ...string,
) (
	fx fixture,
) {
	t.Helper()
	records := make(chan slog.Record, 64)
	runDir := t.TempDir()
	base := append([]string{"PATH=" + os.Getenv("PATH")}, env...)
	runner, err := process.New(binpath.NewResolver(), base, limits, clock.System(), runDir, slog.New(recordHandler{records: records}))
	require.NoError(t, err)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	return fixture{runner: runner, dir: dir, runDir: runDir, records: records}
}

func (fx fixture) shell(
	owner domain.ExtensionID,
	script string,
	args ...string,
) (
	spec brokermodel.Spec,
) {
	return brokermodel.Spec{
		Owner:    owner,
		Template: "sh",
		Program:  "sh",
		Args:     append([]string{"-c", script, "sh"}, args...),
		Dir:      fx.dir,
		Roots:    []string{fx.dir},
		Origin:   domain.UserOrigin(),
	}
}

func (fx fixture) run(
	t *testing.T,
	spec brokermodel.Spec,
) (
	proc *process.Process,
) {
	t.Helper()
	proc, err := fx.runner.Run(context.Background(), spec)
	require.NoError(t, err)
	t.Cleanup(proc.Drop)
	return proc
}

func newGate(
	t *testing.T,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "gate")
	require.NoError(t, syscall.Mkfifo(path, 0o600))
	return path
}

func openGate(
	t *testing.T,
	path string,
) {
	t.Helper()
	gate, err := os.OpenFile(path, os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = gate.WriteString("\n")
	require.NoError(t, err)
	require.NoError(t, gate.Close())
}

type collected struct {
	stdout    string
	stderr    string
	truncated bool
}

func collect(
	t *testing.T,
	proc *process.Process,
) (
	got collected,
) {
	t.Helper()
	var stdout, stderr strings.Builder
	for {
		chunk, err := proc.Read(context.Background())
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)
		target := &stdout
		if chunk.Stream == brokermodel.Stderr {
			target = &stderr
		}
		target.Write(chunk.Data)
		got.truncated = got.truncated || chunk.Truncated
	}
	got.stdout, got.stderr = stdout.String(), stderr.String()
	return got
}

func nextRecord(
	t *testing.T,
	fx fixture,
) (
	record slog.Record,
) {
	t.Helper()
	select {
	case record = <-fx.records:
		return record
	case <-time.After(waitDeadline):
		require.FailNow(t, "no log record")
		return record
	}
}

func attributes(
	record slog.Record,
) (
	found map[string]slog.Value,
) {
	found = make(map[string]slog.Value)
	record.Attrs(func(attr slog.Attr) bool {
		found[attr.Key] = attr.Value
		return true
	})
	return found
}

func TestProcessDropKillsTheProcess(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))

	proc.Drop()
	_, err := proc.Wait(context.Background())
	require.ErrorIs(t, err, model.ErrCancelled)
}

func TestProcessDropFreesTheSlot(t *testing.T) {
	limits := testLimits()
	limits.PerOwner = 1
	fx := newFixture(t, limits)
	proc := fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	proc.Drop()

	next := fx.run(t, fx.shell(ownerA, `exit 0`))
	code, err := next.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
}

func TestProcessCallsHonourTheirContext(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := proc.Read(ctx)
	require.ErrorIs(t, err, context.Canceled)
	_, err = proc.Wait(ctx)
	require.ErrorIs(t, err, context.Canceled)
}
