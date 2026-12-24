package shell_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

const stopDeadline = 200 * time.Millisecond

func TestWindowManagerIsReadyOnceTheProbeSeesItOwnTheRoot(t *testing.T) {
	t.Setenv(double.StubEnv, double.StubXvfb)
	manager, err := shell.StartWindowManager(context.Background(), os.Args[0], os.Args[0], ":"+double.StubDisplay, double.StubBusAddress, os.Environ(), stopDeadline)
	require.NoError(t, err)
	require.NoError(t, manager.Stop())
}

func TestWindowManagerRefusals(t *testing.T) {
	tests := []struct {
		name    string
		binary  string
		wantErr error
	}{
		{name: "binary is missing", binary: filepath.Join(t.TempDir(), "missing"), wantErr: fs.ErrNotExist},
		{name: "exits before owning the root", binary: testkit.Program(t, "true"), wantErr: shell.ErrManagerExited},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := shell.StartWindowManager(context.Background(), tc.binary, testkit.Program(t, "false"), ":"+double.StubDisplay, double.StubBusAddress, os.Environ(), stopDeadline)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestWindowManagerReportsWhatItWroteBeforeItExited(t *testing.T) {
	manager := filepath.Join(t.TempDir(), "wm")
	require.NoError(t, os.WriteFile(manager, []byte("#!/bin/sh\necho 'cannot open display' >&2\nexit 1\n"), 0o700))
	_, err := shell.StartWindowManager(context.Background(), manager, testkit.Program(t, "false"), ":"+double.StubDisplay, double.StubBusAddress, os.Environ(), stopDeadline)
	require.ErrorIs(t, err, shell.ErrManagerExited)
	require.ErrorContains(t, err, "cannot open display")
}

func TestWindowManagerGivesUpWhenItsContextEnds(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	t.Setenv(double.StubEnv, double.StubHang)
	_, err := shell.StartWindowManager(cancelled, os.Args[0], testkit.Program(t, "false"), ":"+double.StubDisplay, double.StubBusAddress, os.Environ(), stopDeadline)
	require.ErrorIs(t, err, context.Canceled)
}

func TestWindowManagerRunsOnTheSessionBusItIsGiven(t *testing.T) {
	dir := t.TempDir()
	seen := filepath.Join(dir, "bus")
	manager := filepath.Join(dir, "wm")
	probe := filepath.Join(dir, "probe")
	require.NoError(t, os.WriteFile(manager, []byte("#!/bin/sh\necho \"$DBUS_SESSION_BUS_ADDRESS\" > "+seen+".tmp\nmv "+seen+".tmp "+seen+"\nexec sleep 60\n"), 0o700))
	require.NoError(t, os.WriteFile(probe, []byte("#!/bin/sh\n[ -s "+seen+" ] && echo 'window id #'\n"), 0o700))
	started, err := shell.StartWindowManager(context.Background(), manager, probe, ":"+double.StubDisplay, double.StubBusAddress, os.Environ(), stopDeadline)
	require.NoError(t, err)
	require.NoError(t, started.Stop())
	got, err := os.ReadFile(seen)
	require.NoError(t, err)
	require.Equal(t, double.StubBusAddress+"\n", string(got))
}

func TestWindowManagerThatIgnoresTheStopSignalIsKilledWithItsGroup(t *testing.T) {
	dir := t.TempDir()
	trapped := filepath.Join(dir, "trapped")
	manager := filepath.Join(dir, "wm")
	probe := filepath.Join(dir, "probe")
	require.NoError(t, os.WriteFile(manager, []byte("#!/bin/sh\ntrap '' TERM\nsleep 600 &\necho $$ > "+trapped+".tmp\nmv "+trapped+".tmp "+trapped+"\nwait\n"), 0o700))
	require.NoError(t, os.WriteFile(probe, []byte("#!/bin/sh\n[ -s "+trapped+" ] && echo 'window id #'\n"), 0o700))
	started, err := shell.StartWindowManager(context.Background(), manager, probe, ":"+double.StubDisplay, double.StubBusAddress, os.Environ(), stopDeadline)
	require.NoError(t, err)

	require.NoError(t, started.Stop())

	said, err := os.ReadFile(trapped)
	require.NoError(t, err)
	group, err := strconv.Atoi(strings.TrimSpace(string(said)))
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		members, membersErr := reap.GroupMembers(context.Background(), group)
		return membersErr == nil && len(members) == 0
	}, 5*time.Second, 10*time.Millisecond)
}
