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

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/stretchr/testify/require"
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
	spec launch.Spec,
) {
	return launch.Spec{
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
	spec launch.Spec,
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
		if chunk.Stream == stream.Stderr {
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

type stopCase struct {
	name    string
	script  string
	timeout time.Duration
	cancel  bool
	ready   bool
	want    error
}

func checkStop(
	t *testing.T,
	tt stopCase,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, tt.script, newGate(t))
	spec.Timeout = tt.timeout
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	proc, err := fx.runner.Run(ctx, spec)
	require.NoError(t, err)
	if tt.ready {
		chunk, readErr := proc.Read(context.Background())
		require.NoError(t, readErr)
		require.Equal(t, "ready\n", string(chunk.Data))
	}
	if tt.cancel {
		cancel()
	}

	_, err = proc.Wait(context.Background())
	require.ErrorIs(t, err, tt.want)
	_, err = proc.Read(context.Background())
	require.ErrorIs(t, err, tt.want)
	proc.Drop()
}

func TestRunStops(t *testing.T) {
	tests := []stopCase{
		{name: "timeout", script: holdScript, timeout: queueDeadline, want: model.ErrTimeout},
		{name: "call cancelled", script: holdScript, cancel: true, want: model.ErrCancelled},
		{name: "terminate ignored then killed", script: readyHold, cancel: true, ready: true, want: model.ErrCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkStop(t, tt) })
	}
}

func TestRunLogLine(t *testing.T) {
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, `exit 2`, "ghp_abcdefghijklmnopqrstuvwxyz0123")
	spec.TraceID = domain.TraceID("trace-1")
	proc := fx.run(t, spec)
	_, err := proc.Wait(context.Background())
	require.NoError(t, err)
	attrs := attributes(nextRecord(t, fx))
	require.Equal(t, "sh", attrs["program"].String())
	require.Equal(t, "sh", attrs["template"].String())
	require.EqualValues(t, 4, attrs["args"].Int64())
	require.Equal(t, fx.dir, attrs["cwd"].String())
	require.EqualValues(t, 2, attrs["exit"].Int64())
	require.Equal(t, "trace-1", attrs["trace"].String())
	require.NotContains(t, attrs["arguments"].String(), "ghp_abcdefghijklmnopqrstuvwxyz0123")
	require.NotContains(t, attrs, "env")
}

const (
	megabyte   = 1 << 20
	smallChunk = 4 * (32 << 10)
)

func TestOutputBackpressureLosesNothing(t *testing.T) {
	limits := testLimits()
	limits.ChildBuffer = smallChunk
	fx := newFixture(t, limits)
	proc := fx.run(t, fx.shell(ownerA, `head -c 1048576 /dev/zero`))

	got := collect(t, proc)
	require.Len(t, got.stdout, megabyte)
	require.False(t, got.truncated)
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
}

type truncationCase struct {
	name      string
	script    string
	limit     int
	want      int
	truncated bool
}

func checkTruncation(
	t *testing.T,
	tt truncationCase,
) {
	t.Helper()
	limits := testLimits()
	limits.CallOutput = tt.limit
	fx := newFixture(t, limits)
	proc := fx.run(t, fx.shell(ownerA, tt.script))

	got := collect(t, proc)
	require.Len(t, got.stdout+got.stderr, tt.want)
	require.Equal(t, tt.truncated, got.truncated)
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
}

func TestOutputTruncation(t *testing.T) {
	tests := []truncationCase{
		{name: "past the call limit", script: `head -c 1000 /dev/zero`, limit: 100, want: 100, truncated: true},
		{name: "exactly the call limit", script: `head -c 100 /dev/zero`, limit: 100, want: 100},
		{name: "both streams share the limit", script: `head -c 80 /dev/zero; head -c 80 /dev/zero >&2`, limit: 100, want: 100, truncated: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkTruncation(t, tt) })
	}
}

func TestOutputStreams(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `echo e >&2`))
	chunk, err := proc.Read(context.Background())
	require.NoError(t, err)
	require.Equal(t, stream.Stderr, chunk.Stream)
	require.Equal(t, "e\n", string(chunk.Data))
}

type redactCase struct {
	name   string
	arg    string
	want   string
	secret string
}

func checkRedaction(
	t *testing.T,
	tt redactCase,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `exit 0`, tt.arg))
	_, err := proc.Wait(context.Background())
	require.NoError(t, err)

	logged := attributes(nextRecord(t, fx))["arguments"].String()
	require.Contains(t, logged, tt.want)
	if tt.secret != "" {
		require.NotContains(t, logged, tt.secret)
	}
}

func TestLogRedactsSecrets(t *testing.T) {
	tests := []redactCase{
		{name: "github token", arg: "ghp_abcdefghijklmnopqrstuvwxyz0123", want: "***", secret: "abcdefghijklmnopqrstuvwxyz"},
		{name: "gitlab token", arg: "glpat-abcdefghijklmnopqrstuvwxyz", want: "***", secret: "abcdefghijklmnopqrstuvwxyz"},
		{name: "url credentials", arg: "https://user:hunter2@example.com/repo.git", want: "https://***@example.com/repo.git", secret: "hunter2"},
		{name: "authorization header", arg: "Authorization: Bearer abc123", want: "Authorization: ***", secret: "abc123"},
		{name: "token assignment", arg: "token=abc123", want: "token=***", secret: "abc123"},
		{name: "plain", arg: "fetch", want: "fetch"},
		{name: "url without credentials", arg: "https://example.com/a:b@c", want: "https://example.com/a:b@c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkRedaction(t, tt) })
	}
}
