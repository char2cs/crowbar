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

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

const (
	ownerA        = extension.ID("ext-a")
	ownerB        = extension.ID("ext-b")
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
	runner  process.Runner
	dir     string
	runDir  string
	records chan slog.Record
}

func testLimits() (limits launch.Limits) {
	limits = process.DefaultLimits()
	limits.Grace = shortGrace
	limits.DrainWait = shortGrace
	return limits
}

func newFixture(
	t *testing.T,
	limits launch.Limits,
	env ...string,
) (
	fx fixture,
) {
	t.Helper()
	return newFixtureOn(t, system.NewClock(), limits, env...)
}

func newFixtureOn(
	t *testing.T,
	timer clock.Source,
	limits launch.Limits,
	env ...string,
) (
	fx fixture,
) {
	t.Helper()
	records := make(chan slog.Record, 64)
	runDir := t.TempDir()
	base := append([]string{"PATH=" + os.Getenv("PATH")}, env...)
	runner, err := process.New(binpath.NewResolver(), base, limits, timer, runDir, slog.New(recordHandler{records: records}))
	require.NoError(t, err)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	return fixture{runner: runner, dir: dir, runDir: runDir, records: records}
}

func (fx fixture) shell(
	owner extension.ID,
	script string,
	args ...string,
) (
	spec launch.Spec,
) {
	return launch.Spec{
		Owner:    owner,
		Template: "sh",
		Program:  "sh",
		Args:     append([]string{"-c", script, "sh"}, args...),
		Dir:      fx.dir,
		Roots:    []string{fx.dir},
		Origin:   event.UserOrigin(),
	}
}

func (fx fixture) run(
	t *testing.T,
	spec launch.Spec,
) (
	proc process.Process,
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
	stdout string
	stderr string
}

func collect(
	t *testing.T,
	proc process.Process,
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
		if chunk.Stream == stream.Stderr {
			target = &stderr
		}
		target.Write(chunk.Data)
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

type armedTimer struct {
	delay time.Duration
	fire  func()
}

type heldClock struct {
	armed chan armedTimer
}

func (heldClock) Now() time.Time {
	return time.Unix(0, 0)
}

func (c heldClock) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	c.armed <- armedTimer{delay: delay, fire: fire}
	return time.NewTimer(delay)
}

func TestRunEndsAProgramWhenTheGivenClockReachesItsLimit(t *testing.T) {
	held := heldClock{armed: make(chan armedTimer, 16)}
	fx := newFixtureOn(t, held, testLimits())
	spec := fx.shell("git", "exec sleep 600")
	spec.Timeout = time.Minute

	proc := fx.run(t, spec)
	limit := <-held.armed
	require.Equal(t, time.Minute, limit.delay)
	limit.fire()

	_, err := proc.Wait(t.Context())
	require.ErrorIs(t, err, fault.ErrTimeout)
}

func (heldClock) After(
	time.Duration,
) <-chan time.Time {
	return nil
}
