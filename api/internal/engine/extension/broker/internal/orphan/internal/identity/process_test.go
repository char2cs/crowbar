package identity_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan/internal/identity"
)

const endedPID = 1 << 22

func TestCaptureIdentifiesTheLiveProcess(t *testing.T) {
	pid := os.Getpid()

	process, alive, err := identity.Capture(pid)

	require.NoError(t, err)
	require.True(t, alive)
	require.Equal(t, pid, process.Group)
	require.True(t, process.Valid())
}

func TestCaptureIgnoresAnEndedProcess(t *testing.T) {
	_, alive, err := identity.Capture(endedPID)

	require.NoError(t, err)
	require.False(t, alive)
}

func TestProcessValid(t *testing.T) {
	tests := []struct {
		name    string
		process identity.Process
		want    bool
	}{
		{name: "complete", process: identity.Process{Group: 7, Start: "1", Boot: "b"}, want: true},
		{name: "reserved group", process: identity.Process{Group: 1, Start: "1", Boot: "b"}},
		{name: "own group", process: identity.Process{Group: 0, Start: "1", Boot: "b"}},
		{name: "missing start", process: identity.Process{Group: 7, Boot: "b"}},
		{name: "missing boot", process: identity.Process{Group: 7, Start: "1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.process.Valid())
		})
	}
}

func TestProcessOwnedAndReplaced(t *testing.T) {
	process, _, err := identity.Capture(os.Getpid())
	require.NoError(t, err)
	boot, err := identity.BootID()
	require.NoError(t, err)
	tests := []struct {
		name         string
		mutate       func(process *identity.Process)
		boot         string
		wantOwned    bool
		wantReplaced bool
	}{
		{name: "unchanged", mutate: func(*identity.Process) {}, boot: boot, wantOwned: true},
		{name: "other boot", mutate: func(*identity.Process) {}, boot: "another-boot"},
		{name: "other start", mutate: func(process *identity.Process) { process.Start += "1" }, boot: boot, wantReplaced: true},
		{name: "ended", mutate: func(process *identity.Process) { process.Group = endedPID }, boot: boot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidate := process
			tt.mutate(&candidate)

			require.Equal(t, tt.wantOwned, candidate.Owned(tt.boot))
			require.Equal(t, tt.wantReplaced, candidate.Replaced())
		})
	}
}
