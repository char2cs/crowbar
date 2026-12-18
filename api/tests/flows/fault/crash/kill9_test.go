package crash_test

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/crash"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const killWait = time.Minute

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
	boot.Engine,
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
	host *boot.Host,
) int {
	current, err := host.Current()
	if err != nil {
		return 0
	}
	return current.PID()
}

type fakeSource struct {
	err      error
	journal  *[]string
	deadline time.Time
}

func (s *fakeSource) ReadUntil(
	_ context.Context,
	event string,
	deadline time.Time,
) (
	client.Frame,
	error,
) {
	*s.journal = append(*s.journal, "read "+event)
	s.deadline = deadline
	return client.Frame{Event: event}, s.err
}

type killRig struct {
	host    *boot.Host
	source  *fakeSource
	journal []string
	killErr error
}

func (r *killRig) kill(
	pgid int,
) error {
	r.journal = append(r.journal, fmt.Sprintf("kill %d", pgid))
	return r.killErr
}

func newKillRig(
	readErr error,
	killErr error,
	stopErr error,
) (
	rig *killRig,
) {
	rig = &killRig{killErr: killErr}
	victim := &fakeEngine{pid: 41, stopErr: stopErr, journal: &rig.journal}
	start := &queuedStart{engines: []*fakeEngine{victim}}
	rig.host = boot.NewHost(engine.Spec{}, start.Start)
	rig.source = &fakeSource{err: readErr, journal: &rig.journal}
	return rig
}

func TestKill9InjectOnABootedEngine(t *testing.T) {
	cases := []struct {
		name    string
		readErr error
		killErr error
		stopErr func(t *testing.T) error
		wantErr error
		journal []string
	}{
		{name: "kills when the event arrives", stopErr: sigkillExit, journal: []string{"healthy", "read tool.started", "kill 41", "stop"}},
		{name: "event never arrives", readErr: errBoom, wantErr: errBoom, stopErr: noError, journal: []string{"healthy", "read tool.started"}},
		{name: "kill fails", killErr: errBoom, wantErr: errBoom, stopErr: noError, journal: []string{"healthy", "read tool.started", "kill 41"}},
		{name: "engine exits another way", wantErr: &exec.ExitError{}, stopErr: plainExit, journal: []string{"healthy", "read tool.started", "kill 41", "stop"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rig := newKillRig(tc.readErr, tc.killErr, tc.stopErr(t))
			require.NoError(t, rig.host.Boot(context.Background()))
			before := time.Now()

			err := crash.NewKill9(rig.host, rig.source, rig.kill, killWait).Inject(context.Background(), "tool.started")

			requireOutcome(t, err, tc.wantErr)
			require.Equal(t, tc.journal, rig.journal)
			require.False(t, rig.source.deadline.Before(before.Add(killWait)))
		})
	}
}

func TestKill9InjectWithoutAnEventKillsAtOnce(t *testing.T) {
	rig := newKillRig(nil, nil, sigkillExit(t))
	require.NoError(t, rig.host.Boot(context.Background()))

	err := crash.NewKill9(rig.host, rig.source, rig.kill, killWait).Inject(context.Background(), "")

	require.NoError(t, err)
	require.Equal(t, []string{"healthy", "kill 41", "stop"}, rig.journal)
}

func TestKill9InjectBeforeBoot(t *testing.T) {
	rig := newKillRig(nil, nil, nil)

	err := crash.NewKill9(rig.host, rig.source, rig.kill, killWait).Inject(context.Background(), "tool.started")

	require.ErrorIs(t, err, boot.ErrNotBooted)
	require.Empty(t, rig.journal)
}
