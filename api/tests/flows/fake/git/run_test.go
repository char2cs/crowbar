package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

type runCase struct {
	name       string
	args       []string
	interrupt  bool
	wantCode   int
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
	code := Run(Environment{Args: tc.args, Stdout: &stdout, Done: done})
	require.Equal(t, tc.wantCode, code)
	require.Equal(t, tc.wantStdout, stdout.String())
}

func TestRun(t *testing.T) {
	tests := []runCase{
		{name: "version answers at once", args: []string{"--version"}, wantCode: exitClean, wantStdout: versionLine},
		{name: "a command hangs until interrupted", args: []string{"fetch", "origin"}, interrupt: true, wantCode: exitInterrupted},
		{name: "no arguments hang too", interrupt: true, wantCode: exitInterrupted},
		{name: "version with more arguments hangs", args: []string{"--version", "--build-options"}, interrupt: true, wantCode: exitInterrupted},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, bytes.ErrTooLarge }

func TestRunReportsAWriteFailure(t *testing.T) {
	code := Run(Environment{Args: []string{"--version"}, Stdout: failingWriter{}, Done: make(chan struct{})})
	require.Equal(t, exitWriteFailed, code)
}
