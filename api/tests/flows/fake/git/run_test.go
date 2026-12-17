package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

const realCode = 7

type runCase struct {
	name       string
	args       []string
	interrupt  bool
	wantCode   int
	wantReal   []string
	wantStdout string
}

func (tc runCase) run(
	t *testing.T,
) {
	done := make(chan struct{})
	if tc.interrupt {
		close(done)
	}
	var stdout bytes.Buffer
	var delegated []string
	code := Run(Environment{Args: tc.args, Stdout: &stdout, Done: done, Real: func(args []string) int {
		delegated = args
		return realCode
	}})
	require.Equal(t, tc.wantCode, code)
	require.Equal(t, tc.wantReal, delegated)
	require.Equal(t, tc.wantStdout, stdout.String())
}

func TestRun(t *testing.T) {
	tests := []runCase{
		{name: "version answers at once", args: []string{"--version"}, wantCode: exitClean, wantStdout: versionLine},
		{name: "worktree add hangs until interrupted", args: []string{"worktree", "add", "/w", "-b", "x"}, interrupt: true, wantCode: exitInterrupted},
		{name: "other worktree commands go to git", args: []string{"worktree", "list"}, wantCode: realCode, wantReal: []string{"worktree", "list"}},
		{name: "fetch goes to git", args: []string{"fetch", "origin"}, wantCode: realCode, wantReal: []string{"fetch", "origin"}},
		{name: "no arguments go to git", wantCode: realCode},
		{name: "version with more arguments goes to git", args: []string{"--version", "--build-options"}, wantCode: realCode, wantReal: []string{"--version", "--build-options"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type failingWriter struct{}

func (failingWriter) Write(
	[]byte,
) (
	int,
	error,
) {
	return 0, bytes.ErrTooLarge
}

func TestRunReportsAWriteFailure(t *testing.T) {
	code := Run(Environment{Args: []string{"--version"}, Stdout: failingWriter{}, Done: make(chan struct{}), Real: func([]string) int {
		t.Fatal("real git must not run")
		return 0
	}})
	require.Equal(t, exitWriteFailed, code)
}
