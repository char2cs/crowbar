package boot_test

import (
	"context"
	"os/exec"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit/exitcheck"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestHostBoot(t *testing.T) {
	cases := []struct {
		name      string
		startErr  error
		healthErr error
		wantErr   error
		journal   []string
		wantPID   int
	}{
		{name: "healthy engine becomes current", journal: []string{"healthy"}, wantPID: 7},
		{name: "start failure", startErr: testkit.ErrBoom, wantErr: testkit.ErrBoom, journal: []string{}},
		{name: "unhealthy engine is stopped", healthErr: testkit.ErrBoom, wantErr: testkit.ErrBoom, journal: []string{"healthy", "stop"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			journal := []string{}
			booting := &testkit.FakeEngine{Pid: 7, HealthErr: tc.healthErr, Journal: &journal}
			start := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{booting}, Err: tc.startErr}
			host := boot.NewHost(engine.Spec{}, start.Start)

			err := host.Boot(context.Background())

			exitcheck.RequireOutcome(t, err, tc.wantErr)
			require.Equal(t, tc.journal, journal)
			require.Equal(t, tc.wantPID, testkit.CurrentPID(host))
		})
	}
}

func TestHostCurrentBeforeBoot(t *testing.T) {
	host := boot.NewHost(engine.Spec{}, (&testkit.QueuedStart{}).Start)

	_, err := host.Current()

	require.ErrorIs(t, err, boot.ErrNotBooted)
}

func TestHostReboot(t *testing.T) {
	cases := []struct {
		name    string
		stopErr func(t *testing.T) error
		wantErr error
		journal []string
		wantPID int
	}{
		{name: "clean stop", stopErr: exitcheck.NoError, journal: []string{"healthy", "stop", "healthy"}, wantPID: 2},
		{name: "already killed", stopErr: exitcheck.SigkillExit, journal: []string{"healthy", "stop", "healthy"}, wantPID: 2},
		{name: "other exit refuses", stopErr: exitcheck.PlainExit, wantErr: &exec.ExitError{}, journal: []string{"healthy", "stop"}, wantPID: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			journal := []string{}
			first := &testkit.FakeEngine{Pid: 1, StopErr: tc.stopErr(t), Journal: &journal}
			second := &testkit.FakeEngine{Pid: 2, Journal: &journal}
			start := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{first, second}}
			host := boot.NewHost(engine.Spec{}, start.Start)
			require.NoError(t, host.Boot(context.Background()))

			err := host.Reboot(context.Background())

			exitcheck.RequireOutcome(t, err, tc.wantErr)
			require.Equal(t, tc.journal, journal)
			require.Equal(t, tc.wantPID, testkit.CurrentPID(host))
		})
	}
}

func TestHostRebootWithoutEngine(t *testing.T) {
	journal := []string{}
	start := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{{Pid: 9, Journal: &journal}}}
	host := boot.NewHost(engine.Spec{}, start.Start)

	require.NoError(t, host.Reboot(context.Background()))

	require.Equal(t, []string{"healthy"}, journal)
}

func TestHostStop(t *testing.T) {
	cases := []struct {
		name    string
		stopErr func(t *testing.T) error
		wantErr error
	}{
		{name: "clean stop", stopErr: exitcheck.NoError},
		{name: "already killed by a fault", stopErr: exitcheck.SigkillExit},
		{name: "other exit refuses", stopErr: exitcheck.PlainExit, wantErr: &exec.ExitError{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			journal := []string{}
			first := &testkit.FakeEngine{Pid: 1, StopErr: tc.stopErr(t), Journal: &journal}
			start := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{first}}
			host := boot.NewHost(engine.Spec{}, start.Start)
			require.NoError(t, host.Boot(context.Background()))

			exitcheck.RequireOutcome(t, host.Stop(context.Background()), tc.wantErr)
		})
	}
}

func TestHostStopWithoutEngine(t *testing.T) {
	host := boot.NewHost(engine.Spec{}, (&testkit.QueuedStart{}).Start)
	require.ErrorIs(t, host.Stop(context.Background()), boot.ErrNotBooted)
}
