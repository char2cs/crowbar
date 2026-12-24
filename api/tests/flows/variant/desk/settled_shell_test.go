package desk_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

type journal struct {
	entries []string
	failOn  string
}

func (j *journal) record(
	entry string,
) error {
	j.entries = append(j.entries, entry)
	if entry == j.failOn {
		return errBoom
	}
	return nil
}

func (j *journal) Settled(
	context.Context,
) error {
	return j.record("settled")
}

func (j *journal) Restart(
	context.Context,
) error {
	return j.record("restart")
}

var errBoom = errors.New("boom")

func TestSettledShellAwaitsItsSupervisorAtLaunchAndAfterARestart(t *testing.T) {
	tests := []struct {
		name        string
		failOn      string
		wantLaunch  error
		wantRestart error
		want        []string
	}{
		{name: "both are awaited", want: []string{"settled", "restart", "settled"}},
		{name: "the launch never settles", failOn: "settled", wantLaunch: errBoom, want: []string{"settled"}},
		{name: "the restart fails", failOn: "restart", wantRestart: errBoom, want: []string{"settled", "restart"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			log := &journal{failOn: tc.failOn}
			shell, err := desk.Settled(context.Background(), desk.Shell{Supervision: log, Restarter: log})
			require.ErrorIs(t, err, tc.wantLaunch)
			requireRestart(t, shell, err, tc.wantRestart)
			require.Equal(t, tc.want, log.entries)
		})
	}
}

func requireRestart(
	t *testing.T,
	shell desk.Shell,
	launched error,
	want error,
) {
	t.Helper()
	if launched != nil {
		return
	}
	require.ErrorIs(t, shell.Restarter.Restart(context.Background()), want)
}

func TestSettledShellLeavesAShellWithoutASupervisorAlone(t *testing.T) {
	log := &journal{}
	shell, err := desk.Settled(context.Background(), desk.Shell{Restarter: log})
	require.NoError(t, err)
	require.NoError(t, shell.Restarter.Restart(context.Background()))
	require.Equal(t, []string{"restart"}, log.entries)
}
