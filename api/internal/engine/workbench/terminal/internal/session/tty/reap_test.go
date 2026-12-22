package tty

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReap(t *testing.T) {
	tests := []struct {
		name string
		cmd  func(t *testing.T) *exec.Cmd
		want int
	}{
		{name: "nil command", cmd: func(*testing.T) *exec.Cmd { return nil }, want: -1},
		{name: "clean exit", cmd: func(t *testing.T) *exec.Cmd {
			t.Helper()
			return started(t, "exit 0")
		}, want: 0},
		{name: "non-zero exit", cmd: func(t *testing.T) *exec.Cmd {
			t.Helper()
			return started(t, "exit 7")
		}, want: 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, Reap(tt.cmd(t))) })
	}
}

func started(
	t *testing.T,
	script string,
) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "/bin/sh", "-c", script)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	return cmd
}

func TestIsNormalClose(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "eof", err: io.EOF, want: true},
		{name: "closed file", err: os.ErrClosed, want: true},
		{name: "eio", err: syscall.EIO, want: true},
		{name: "other", err: errors.New("boom"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, IsNormalClose(tt.err)) })
	}
}
