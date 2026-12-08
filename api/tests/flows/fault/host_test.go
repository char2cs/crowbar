package fault_test

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

var errBoom = errors.New("boom")

type fakeEngine struct {
	pid       int
	healthErr error
	stopErr   error
	journal   *[]string
}

func (e *fakeEngine) PID() int {
	return e.pid
}

func (e *fakeEngine) WaitHealthy(
	context.Context,
) error {
	*e.journal = append(*e.journal, "healthy")
	return e.healthErr
}

func (e *fakeEngine) Stop(
	context.Context,
) error {
	*e.journal = append(*e.journal, "stop")
	return e.stopErr
}

type queuedStart struct {
	engines []*fakeEngine
	err     error
	starts  int
}

func (q *queuedStart) Start(
	_ context.Context,
	_ engine.Spec,
) (
	fault.Engine,
	error,
) {
	if q.err != nil {
		return nil, q.err
	}
	next := q.engines[q.starts]
	q.starts++
	return next, nil
}

func exitOf(
	t *testing.T,
	script string,
) error {
	t.Helper()
	err := exec.CommandContext(context.Background(), "sh", "-c", script).Run()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	return err
}

func sigkillExit(
	t *testing.T,
) error {
	t.Helper()
	return exitOf(t, "kill -9 $$")
}

func plainExit(
	t *testing.T,
) error {
	t.Helper()
	return exitOf(t, "exit 3")
}

func noError(
	*testing.T,
) error {
	return nil
}

func timedOut(
	*testing.T,
) error {
	return engine.ErrStopTimeout
}

func requireOutcome(
	t *testing.T,
	err error,
	want error,
) {
	t.Helper()
	var exit *exec.ExitError
	switch {
	case want == nil:
		require.NoError(t, err)
	case errors.As(want, &exit):
		require.ErrorAs(t, err, &exit)
	default:
		require.ErrorIs(t, err, want)
	}
}

func currentPID(
	host *fault.Host,
) int {
	current, err := host.Current()
	if err != nil {
		return 0
	}
	return current.PID()
}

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
		{name: "start failure", startErr: errBoom, wantErr: errBoom, journal: []string{}},
		{name: "unhealthy engine is stopped", healthErr: errBoom, wantErr: errBoom, journal: []string{"healthy", "stop"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			journal := []string{}
			booting := &fakeEngine{pid: 7, healthErr: tc.healthErr, journal: &journal}
			start := &queuedStart{engines: []*fakeEngine{booting}, err: tc.startErr}
			host := fault.NewHost(engine.Spec{}, start.Start)

			err := host.Boot(context.Background())

			requireOutcome(t, err, tc.wantErr)
			require.Equal(t, tc.journal, journal)
			require.Equal(t, tc.wantPID, currentPID(host))
		})
	}
}

func TestHostCurrentBeforeBoot(t *testing.T) {
	host := fault.NewHost(engine.Spec{}, (&queuedStart{}).Start)

	_, err := host.Current()

	require.ErrorIs(t, err, fault.ErrNotBooted)
}

func TestHostReboot(t *testing.T) {
	cases := []struct {
		name    string
		stopErr func(t *testing.T) error
		wantErr error
		journal []string
		wantPID int
	}{
		{name: "clean stop", stopErr: noError, journal: []string{"healthy", "stop", "healthy"}, wantPID: 2},
		{name: "already killed", stopErr: sigkillExit, journal: []string{"healthy", "stop", "healthy"}, wantPID: 2},
		{name: "other exit refuses", stopErr: plainExit, wantErr: &exec.ExitError{}, journal: []string{"healthy", "stop"}, wantPID: 1},
		{name: "stop timeout refuses", stopErr: timedOut, wantErr: engine.ErrStopTimeout, journal: []string{"healthy", "stop"}, wantPID: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			journal := []string{}
			first := &fakeEngine{pid: 1, stopErr: tc.stopErr(t), journal: &journal}
			second := &fakeEngine{pid: 2, journal: &journal}
			start := &queuedStart{engines: []*fakeEngine{first, second}}
			host := fault.NewHost(engine.Spec{}, start.Start)
			require.NoError(t, host.Boot(context.Background()))

			err := host.Reboot(context.Background())

			requireOutcome(t, err, tc.wantErr)
			require.Equal(t, tc.journal, journal)
			require.Equal(t, tc.wantPID, currentPID(host))
		})
	}
}

func TestHostRebootWithoutEngine(t *testing.T) {
	journal := []string{}
	start := &queuedStart{engines: []*fakeEngine{{pid: 9, journal: &journal}}}
	host := fault.NewHost(engine.Spec{}, start.Start)

	require.NoError(t, host.Reboot(context.Background()))

	require.Equal(t, []string{"healthy"}, journal)
}

func TestHostStop(t *testing.T) {
	cases := []struct {
		name    string
		stopErr func(t *testing.T) error
		wantErr error
	}{
		{name: "clean stop", stopErr: noError},
		{name: "already killed by a fault", stopErr: sigkillExit},
		{name: "other exit refuses", stopErr: plainExit, wantErr: &exec.ExitError{}},
		{name: "stop timeout refuses", stopErr: timedOut, wantErr: engine.ErrStopTimeout},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			journal := []string{}
			first := &fakeEngine{pid: 1, stopErr: tc.stopErr(t), journal: &journal}
			start := &queuedStart{engines: []*fakeEngine{first}}
			host := fault.NewHost(engine.Spec{}, start.Start)
			require.NoError(t, host.Boot(context.Background()))

			requireOutcome(t, host.Stop(context.Background()), tc.wantErr)
		})
	}
}

func TestHostStopWithoutEngine(t *testing.T) {
	host := fault.NewHost(engine.Spec{}, (&queuedStart{}).Start)
	require.ErrorIs(t, host.Stop(context.Background()), fault.ErrNotBooted)
}
