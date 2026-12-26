package desktop_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/desktop"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func TestDisplayReportsTheNumberTheServerChose(t *testing.T) {
	t.Setenv(double.StubEnv, double.StubXvfb)
	display, err := desktop.StartDisplay(context.Background(), os.Args[0], "800x600x24")
	require.NoError(t, err)
	require.Equal(t, ":"+double.StubDisplay, display.Name())
	require.NoError(t, display.Stop())
}

type displayRefusal struct {
	name   string
	binary string
	want   error
}

func checkDisplayRefusal(
	t *testing.T,
	tc displayRefusal,
) {
	t.Helper()
	_, err := desktop.StartDisplay(context.Background(), tc.binary, "800x600x24")
	require.Error(t, err)
	if tc.want != nil {
		require.ErrorIs(t, err, tc.want)
	}
}

func TestDisplayRefusals(t *testing.T) {
	tests := []displayRefusal{
		{name: "exits without a number", binary: testkit.Program(t, "true"), want: desktop.ErrDisplayExited},
		{name: "binary is missing", binary: filepath.Join(t.TempDir(), "missing")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkDisplayRefusal(t, tc)
		})
	}
}

func TestDisplayKeepsTheServerWhenItsLastClientLeaves(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "xvfb")
	require.NoError(t, os.WriteFile(binary, []byte("#!/bin/sh\necho \"$@\" > \"$(dirname \"$0\")/args\"\necho 7 >&3\nexec sleep 60\n"), 0o700))
	display, err := desktop.StartDisplay(context.Background(), binary, "800x600x24")
	require.NoError(t, err)
	require.NoError(t, display.Stop())
	args, err := os.ReadFile(filepath.Join(dir, "args"))
	require.NoError(t, err)
	require.Contains(t, strings.Fields(string(args)), "-noreset")
}

func TestDisplayGivesUpWhenItsContextEnds(t *testing.T) {
	t.Setenv(double.StubEnv, double.StubHang)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := desktop.StartDisplay(ctx, os.Args[0], "800x600x24")
	require.ErrorIs(t, err, context.Canceled)
}
