package crash_test

import (
	"context"
	"fmt"
	"os/exec"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit/exitcheck"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/crash"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const killWait = time.Minute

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
	victim := &testkit.FakeEngine{Pid: 41, StopErr: stopErr, Journal: &rig.journal}
	start := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{victim}}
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
		{name: "kills when the event arrives", stopErr: exitcheck.SigkillExit, journal: []string{"healthy", "read tool.started", "kill 41", "stop"}},
		{name: "event never arrives", readErr: testkit.ErrBoom, wantErr: testkit.ErrBoom, stopErr: exitcheck.NoError, journal: []string{"healthy", "read tool.started"}},
		{name: "kill fails", killErr: testkit.ErrBoom, wantErr: testkit.ErrBoom, stopErr: exitcheck.NoError, journal: []string{"healthy", "read tool.started", "kill 41"}},
		{name: "engine exits another way", wantErr: &exec.ExitError{}, stopErr: exitcheck.PlainExit, journal: []string{"healthy", "read tool.started", "kill 41", "stop"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rig := newKillRig(tc.readErr, tc.killErr, tc.stopErr(t))
			require.NoError(t, rig.host.Boot(context.Background()))
			before := time.Now()

			err := crash.NewKill9(rig.host, rig.source, rig.kill, killWait).Inject(context.Background(), "tool.started")

			exitcheck.RequireOutcome(t, err, tc.wantErr)
			require.Equal(t, tc.journal, rig.journal)
			require.False(t, rig.source.deadline.Before(before.Add(killWait)))
		})
	}
}

func TestKill9InjectWithoutAnEventKillsAtOnce(t *testing.T) {
	rig := newKillRig(nil, nil, exitcheck.SigkillExit(t))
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
