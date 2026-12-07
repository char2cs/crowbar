package terminal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accessterminal "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type fakeKiller struct {
	killed []string
	err    error
}

func (k *fakeKiller) Kill(
	_ context.Context,
	sessionID string,
) error {
	k.killed = append(k.killed, sessionID)
	return k.err
}

func TestReaper_Kill(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr error
	}{
		{name: "kills the session"},
		{name: "unknown session is reported", err: workbench.ErrSessionNotFound, wantErr: workbench.ErrSessionNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			killer := &fakeKiller{err: tt.err}

			err := accessterminal.NewReaper(killer).Kill(context.Background(), "session-1")

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, []string{"session-1"}, killer.killed)
		})
	}
}
