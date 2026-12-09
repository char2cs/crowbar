package shell_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestSupervisionSettles(t *testing.T) {
	tests := []struct {
		name    string
		log     string
		wantErr error
	}{
		{name: "the supervisor gave up", log: "daemon: Starting\ndaemon: GaveUp { report: x }\n"},
		{name: "the supervisor is still respawning", log: "daemon: Recovering { attempt: 1 }\n", wantErr: shell.ErrNeverSettled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "shell.log")
			require.NoError(t, os.WriteFile(log, []byte(tc.log), 0o600))
			err := shell.NewSupervision(log, time.Millisecond, 20*time.Millisecond).Settled(context.Background())
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestSupervisionReportsAMissingLog(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "shell.log")
	err := shell.NewSupervision(missing, time.Millisecond, time.Second).Settled(context.Background())
	require.ErrorIs(t, err, os.ErrNotExist)
}
