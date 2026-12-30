package program_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/program"
)

const (
	saysGoodbye   = `trap 'echo last words; exit 0' TERM; exec 3>"$1"; (echo ready >&3; read line < "$2") & wait`
	ignoresTheAsk = `trap '' TERM; exec 3>"$1"; echo ready >&3; read line < "$2"`
	ownGroupChild = `set -m; exec 3>"$1"; (trap '' TERM; echo ready >&3; read line < "$2") & wait`
	leavesAChild  = `set -m; (echo ready > "$1"; exec 3>"$3"; read line < "$2") & read line < "$1"; echo done`
	escapes       = `perl -MPOSIX -e 'POSIX::setsid(); exec "bash", "-c", q{echo ready > "$1"; exec 3>"$3"; read line < "$2"}, "bash", @ARGV' "$1" "$2" "$3" & read line < "$1"; echo done`
)

func TestRunning_CancelAsksAndTheLastLinesArrive(t *testing.T) {
	f := ready(t)
	alive, hold := fifo(t, "alive"), fifo(t, "hold")
	ctx, cancel := context.WithCancel(t.Context())
	out := &bytes.Buffer{}
	answered := f.start(ctx, f.script(saysGoodbye, alive, hold), printing(out, io.Discard))
	heard := listen(t, alive)
	heard.line(t)

	cancel()
	got := <-answered

	require.NoError(t, got.err)
	assert.True(t, got.exit.Stopped)
	assert.Equal(t, "last words\n", out.String())
	heard.untilEverybodyIsGone(t)
}

func TestRunning_CancelForcesWhatIgnoresTheAskAfterTheGrace(t *testing.T) {
	tests := []struct {
		name   string
		script string
	}{
		{"the program itself", ignoresTheAsk},
		{"a child in a group of its own", ownGroupChild},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := ready(t)
			alive, hold := fifo(t, "alive"), fifo(t, "hold")
			ctx, cancel := context.WithCancel(t.Context())
			answered := f.start(ctx, f.script(tt.script, alive, hold), quiet())
			heard := listen(t, alive)
			heard.line(t)

			cancel()
			held := <-f.clock.armed
			held.fire <- time.Time{}
			got := <-answered

			assert.Equal(t, grace, held.delay)
			require.NoError(t, got.err)
			assert.True(t, got.exit.Stopped)
			heard.untilEverybodyIsGone(t)
		})
	}
}

func TestRunning_AProgramThatEndsTakesWhatItLeftWithIt(t *testing.T) {
	f := ready(t)
	started, hold, alive := fifo(t, "started"), fifo(t, "hold"), fifo(t, "alive")
	out := &bytes.Buffer{}
	answered := f.start(t.Context(), f.script(leavesAChild, started, hold, alive), printing(out, io.Discard))
	heard := listen(t, alive)

	got := <-answered

	require.NoError(t, got.err)
	assert.False(t, got.exit.Stopped)
	assert.Equal(t, "done\n", out.String())
	heard.untilEverybodyIsGone(t)
}

const childOfItsOwnSession = `perl -MPOSIX -e 'POSIX::setsid(); exec "bash", "-c", q{trap "" TERM; exec 3>"$1"; echo ready >&3; read line < "$2"}, "bash", @ARGV' "$1" "$2" & wait`

func TestRunning_WhomCancelFoundIsStillForcedAfterTheirParentIsGone(t *testing.T) {
	f := ready(t)
	alive, hold := fifo(t, "alive"), fifo(t, "hold")
	ctx, cancel := context.WithCancel(t.Context())
	answered := f.start(ctx, f.script(childOfItsOwnSession, alive, hold), quiet())
	heard := listen(t, alive)
	heard.line(t)

	cancel()
	held := <-f.clock.armed
	held.fire <- time.Time{}
	got := <-answered

	require.NoError(t, got.err)
	heard.untilEverybodyIsGone(t)
}

func TestRunning_AListingThatFailsStillEndsTheProgram(t *testing.T) {
	blind := errors.New("can't list")
	tests := []struct {
		name   string
		script string
		fire   int
	}{
		{"a program that ends when asked", `exec 3>"$1"; echo ready >&3; read line < "$2"`, 0},
		{"a program that has to be forced", `trap '' TERM; exec 3>"$1"; echo ready >&3; read line < "$2"`, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := listing(t, failingWith(blind))
			alive, hold := fifo(t, "alive"), fifo(t, "hold")
			ctx, cancel := context.WithCancel(t.Context())
			answered := f.start(ctx, f.script(tt.script, alive, hold), quiet())
			heard := listen(t, alive)
			heard.line(t)

			cancel()
			fireGraces(f.clock, tt.fire)
			got := <-answered

			require.ErrorIs(t, got.err, blind)
			assert.True(t, got.exit.Stopped)
			heard.untilEverybodyIsGone(t)
		})
	}
}

type reapWatch struct {
	seen chan bool
}

func (w reapWatch) Add(
	pid int,
) (
	err error,
) {
	gone, err := os.Open(os.Getenv(endedPipe))
	if err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, gone)
	_, alive, captured := identity.Capture(pid)
	w.seen <- alive
	return errors.Join(err, captured, gone.Close())
}

func (reapWatch) Remove(
	int,
) (
	err error,
) {
	return nil
}

func TestRunning_AProgramThatEndsAtOnceIsStillKnownByItsStart(t *testing.T) {
	for range 20 {
		ended := fifo(t, "ended")
		t.Setenv(endedPipe, ended)
		watch := reapWatch{seen: make(chan bool, 1)}
		leaders := make(chan identity.Process, 16)
		runner := program.New(watch, noting(leaders), newHeldClock(), grace)
		f := fixture{runner: runner, dir: t.TempDir()}

		got := <-f.start(t.Context(), f.script(`exec 3>"$1"`, ended), quiet())

		require.NoError(t, got.err)
		require.True(t, <-watch.seen, "the program was reaped before its identity was taken")
		require.NotEmpty(t, (<-leaders).Start)
	}
}

func TestRunning_ACancelledContextStartsNothing(t *testing.T) {
	f := ready(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	got := <-f.start(ctx, f.script("echo ran"), quiet())

	require.NoError(t, got.err)
	assert.Equal(t, program.Exit{Code: -1, Stopped: true}, got.exit)
}

func TestRunning_WhatEscapedTheFamilyDoesNotKeepTheProgramGoing(t *testing.T) {
	f := ready(t)
	started, hold, alive := fifo(t, "started"), fifo(t, "hold"), fifo(t, "alive")
	out := &bytes.Buffer{}
	answered := f.start(t.Context(), f.script(escapes, started, hold, alive), printing(out, io.Discard))
	listen(t, alive)

	for range 2 {
		held := <-f.clock.armed
		held.fire <- time.Time{}
	}
	got := <-answered

	require.NoError(t, got.err)
	assert.Equal(t, "done\n", out.String())
	require.NoError(t, os.WriteFile(hold, []byte("\n"), 0o600))
}
