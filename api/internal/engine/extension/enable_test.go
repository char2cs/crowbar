package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	extensionuse "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

var (
	_ extensionlife.CommandPower   = (*extension.Extension)(nil)
	_ extensionlife.ReconcilePower = (*extension.Extension)(nil)
	_ extensionuse.Switcher        = (*extension.Extension)(nil)
)

func TestEnable(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"activates once per open space", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
			r.ext.SpaceOpened(spaceOne)
			r.ext.SpaceOpened(spaceTwo)

			require.NoError(t, r.ext.Enable(context.Background(), demoID))

			events := r.guest.called("on-event")
			require.Len(t, events, 2)
			require.Equal(t, "extension.activated", events[0].args[1])
		}},
		{"waits for the first call when no space is open", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			require.NoError(t, r.ext.Enable(context.Background(), demoID))

			require.Empty(t, r.guest.called("on-event"))
			require.Zero(t, r.guest.instances())
		}},
		{"is idempotent when already on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.NoError(t, r.ext.Enable(context.Background(), demoID))
		}},
		{"refuses an extension that is not installed", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.ErrorIs(t, r.ext.Enable(context.Background(), "absent"), fault.ErrNotFound)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

func TestDisable(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"stops admitting calls", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.ext.Disable(context.Background(), demoID))

			_, err := r.ext.Action(context.Background(), demoID, "act", domain.UserOrigin(), extension.CallContext{}, "{}")

			require.ErrorIs(t, err, fault.ErrUnavailable)
			require.ErrorContains(t, err, "demo is off")
		}},
		{"clears the ignore patterns of its folders", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.NoError(t, r.ext.Disable(context.Background(), demoID))

			require.ElementsMatch(t, []ignoreCall{
				{space: spaceOne, key: "worktree-a"},
			}, r.ignore.calls)
		}},
		{"fails the parked calls of the extension as off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			waitID := r.ext.Pending(demoID, 1<<40, []byte(`{}`), "topic")

			require.NoError(t, r.ext.Disable(context.Background(), demoID))

			require.ErrorIs(t, r.ext.Complete(demoID, waitID, []byte(`{}`)), fault.ErrInvalid)
		}},
		{"drops its tools", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.ext.Disable(context.Background(), demoID))

			require.Empty(t, r.ext.Tools(demoID))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

func TestRestart(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	r.ext.Restart(demoID)

	status, err := r.ext.Status(demoID)
	require.NoError(t, err)
	require.Zero(t, status.Crashes)
}
