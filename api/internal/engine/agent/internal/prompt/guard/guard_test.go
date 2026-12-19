package guard_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
)

func newGuard(
	w *world.World,
) *guard.Guard {
	settler := settle.New(settle.Deps{Ledger: w.Ledger, Runners: w.Live, Launches: w.Live})
	return guard.New(guard.Deps{Ledger: w.Ledger, Runners: w.Live, Settler: settler})
}

func TestGuardRequireNotBusy(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *world.World)
		wantErr error
	}{
		{"idle thread", func(*testing.T, *world.World) {}, nil},
		{"running turn", func(t *testing.T, w *world.World) { w.RunningTurn(t) }, refusal.ErrBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			tc.prepare(t, w)

			err := newGuard(w).RequireNotBusy(t.Context(), world.ThreadID)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestGuardRequireNoPending(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *world.World)
		wantErr error
	}{
		{"nothing pending", func(*testing.T, *world.World) {}, nil},
		{"a live runner's prompt pending", func(t *testing.T, w *world.World) { w.PendingReceipt(t) }, refusal.ErrBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			tc.prepare(t, w)

			err := newGuard(w).RequireNoPending(t.Context(), world.ThreadID)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestGuardRequireAcceptingNeedsAnIdleThreadWithNothingPending(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *world.World)
		wantErr error
	}{
		{"idle", func(*testing.T, *world.World) {}, nil},
		{"busy", func(t *testing.T, w *world.World) { w.RunningTurn(t) }, refusal.ErrBusy},
		{"pending", func(t *testing.T, w *world.World) { w.PendingReceipt(t) }, refusal.ErrBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			tc.prepare(t, w)

			err := newGuard(w).RequireAccepting(t.Context(), world.ThreadID)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestGuardRequireIdle(t *testing.T) {
	tests := []struct {
		name     string
		thread   string
		runnerID string
		busy     bool
		wantErr  error
	}{
		{"unknown thread", "nope", world.RunnerOne, false, refusal.ErrSessionUnavailable},
		{"another runner holds it", world.ThreadID, "other", false, refusal.ErrBusy},
		{"the runner is mid turn", world.ThreadID, world.RunnerOne, true, refusal.ErrBusy},
		{"the runner is idle", world.ThreadID, world.RunnerOne, false, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			if tc.busy {
				w.RunningTurn(t)
			}

			err := newGuard(w).RequireIdle(t.Context(), tc.thread, tc.runnerID)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
