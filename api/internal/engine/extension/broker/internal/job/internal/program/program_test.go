package program_test

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/family"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/program"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

const (
	grace = 10 * time.Second
	shell = "/bin/bash"
)

type waiting struct {
	delay time.Duration
	fire  chan time.Time
}

type heldClock struct {
	armed chan waiting
}

func newHeldClock() heldClock {
	return heldClock{armed: make(chan waiting, 16)}
}

func (heldClock) Now() time.Time {
	return time.Unix(0, 0)
}

func (c heldClock) After(
	delay time.Duration,
) <-chan time.Time {
	held := waiting{delay: delay, fire: make(chan time.Time, 1)}
	c.armed <- held
	return held.fire
}

func (c heldClock) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	return time.AfterFunc(delay, fire)
}

type fixture struct {
	runner  program.Runner
	clock   heldClock
	records string
	dir     string
}

const endedPipe = "PROGRAM_TEST_ENDED"

type lister func(identity.Process, ...identity.Process) ([]identity.Process, error)

func failingWith(
	err error,
) lister {
	return func(
		identity.Process,
		...identity.Process,
	) (
		[]identity.Process,
		error,
	) {
		return nil, err
	}
}

func noting(
	leaders chan<- identity.Process,
) lister {
	return func(
		leader identity.Process,
		known ...identity.Process,
	) (
		[]identity.Process,
		error,
	) {
		leaders <- leader
		return family.Members(leader, known...)
	}
}

func fireGraces(
	clock heldClock,
	count int,
) {
	for range count {
		held := <-clock.armed
		held.fire <- time.Time{}
	}
}

func ready(t *testing.T) fixture {
	t.Helper()
	return listing(t, family.Members)
}

func listing(
	t *testing.T,
	members lister,
) fixture {
	t.Helper()
	records := t.TempDir()
	store, err := orphan.NewStore(records)
	require.NoError(t, err)
	clock := newHeldClock()
	return fixture{runner: program.New(store, members, clock, grace), clock: clock, records: records, dir: t.TempDir()}
}

func (f fixture) script(
	text string,
	args ...string,
) (
	command *exec.Cmd,
) {
	return &exec.Cmd{
		Path: shell,
		Args: append([]string{shell, "-c", text, "bash"}, args...),
		Dir:  f.dir,
		Env:  []string{"PATH=/usr/bin:/bin"},
	}
}

type answer struct {
	exit program.Exit
	err  error
}

func (f fixture) start(
	ctx context.Context,
	command *exec.Cmd,
	streams program.Streams,
) (
	answered <-chan answer,
) {
	finished := make(chan answer, 1)
	if streams.Started == nil {
		streams.Started = func() {}
	}
	go func() {
		exit, err := f.runner.Run(ctx, command, streams)
		finished <- answer{exit: exit, err: err}
	}()
	answered = finished
	return answered
}

func printing(
	out io.Writer,
	log io.Writer,
) (
	streams program.Streams,
) {
	return program.Streams{Output: out, Log: log}
}

func quiet() (
	streams program.Streams,
) {
	return printing(io.Discard, io.Discard)
}

func fifo(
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

type listener struct {
	file   *os.File
	reader *bufio.Reader
}

func listen(
	t *testing.T,
	path string,
) listener {
	t.Helper()
	file, err := os.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, file.Close()) })
	return listener{file: file, reader: bufio.NewReader(file)}
}

func (l listener) line(t *testing.T) string {
	t.Helper()
	line, err := l.reader.ReadString('\n')
	require.NoError(t, err)
	return line
}

func (l listener) untilEverybodyIsGone(t *testing.T) {
	t.Helper()
	_, err := io.Copy(io.Discard, l.reader)
	require.NoError(t, err)
}

func TestNew_RunsAProgramToItsEnd(t *testing.T) {
	f := ready(t)
	out, log := &bytes.Buffer{}, &bytes.Buffer{}
	command := f.script(`read line; echo "got $line in $PWD with $GIVEN"; echo aside >&2; exit 3`)
	command.Env = append(command.Env, "GIVEN=this")
	streams := printing(out, log)
	streams.Input = []byte("input\n")

	got := <-f.start(t.Context(), command, streams)

	require.NoError(t, got.err)
	assert.Equal(t, program.Exit{Code: 3}, got.exit)
	resolved, err := filepath.EvalSymlinks(f.dir)
	require.NoError(t, err)
	assert.Equal(t, "got input in "+resolved+" with this\n", out.String())
	assert.Equal(t, "aside\n", log.String())
	left, err := os.ReadDir(f.records)
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestNew_SaysWhichSignalEndedAProgram(t *testing.T) {
	f := ready(t)

	got := <-f.start(t.Context(), f.script(`kill -KILL $$`), quiet())

	require.NoError(t, got.err)
	assert.Equal(t, program.Exit{Code: -1, Signal: "killed"}, got.exit)
}
