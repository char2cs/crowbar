package proc_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/proc"
)

func TestSupervisionSettles(t *testing.T) {
	tests := []struct {
		name    string
		log     string
		wantErr error
	}{
		{name: "the supervisor gave up", log: "daemon: Starting\ndaemon: GaveUp { report: x }\n"},
		{name: "the supervisor is still respawning", log: "daemon: Recovering { attempt: 1 }\n", wantErr: proc.ErrNeverSettled},
		{name: "a relaunched supervisor is still respawning", log: "daemon: Starting\ndaemon: GaveUp\ndaemon: Starting\n", wantErr: proc.ErrNeverSettled},
		{name: "the gave up of a run that has quit does not count", log: "daemon: Starting\ndaemon: GaveUp\ndaemon: Stopped\n", wantErr: proc.ErrNeverSettled},
		{name: "a relaunched supervisor gave up", log: "daemon: Starting\ndaemon: GaveUp\ndaemon: Starting\ndaemon: GaveUp\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "shell.log")
			require.NoError(t, os.WriteFile(log, []byte(tc.log), 0o600))
			err := proc.NewSupervision(log, time.Millisecond, 20*time.Millisecond).Settled(context.Background())
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestSupervisionReportsAMissingLog(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "shell.log")
	err := proc.NewSupervision(missing, time.Millisecond, time.Second).Settled(context.Background())
	require.ErrorIs(t, err, os.ErrNotExist)
}
