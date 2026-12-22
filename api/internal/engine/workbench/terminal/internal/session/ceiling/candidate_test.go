package ceiling

import (
	"testing"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
)

func TestCandidateOf(t *testing.T) {
	at := time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		build        func(t *testing.T) *entry.Entry
		wantState    entry.State
		wantDetached bool
		wantIdle     bool
	}{
		{
			name: "a suspended entry is neither detached nor idle",
			build: func(*testing.T) *entry.Entry {
				return &entry.Entry{ID: "e", State: entry.Suspended, LastActive: at}
			},
			wantState: entry.Suspended,
		},
		{
			name: "a command session is neither detached nor idle",
			build: func(t *testing.T) *entry.Entry {
				t.Helper()
				return newRig(t).spawnCommand(t, "e", domainterminal.Owner{SpaceID: "sp"}, at)
			},
			wantState: entry.Live,
		},
		{
			name: "an unattended idle shell is detached and idle",
			build: func(t *testing.T) *entry.Entry {
				t.Helper()
				return newRig(t).spawnShell(t, "e", domainterminal.Owner{SpaceID: "sp"}, at)
			},
			wantState:    entry.Live,
			wantDetached: true,
			wantIdle:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ent := tt.build(t)

			got := candidateOf(ent)

			assert.Same(t, ent, got.ent)
			assert.Equal(t, at, got.lastActive)
			assert.Equal(t, tt.wantState, got.state)
			assert.Equal(t, tt.wantDetached, got.detached)
			assert.Equal(t, tt.wantIdle, got.idle)
		})
	}
}
