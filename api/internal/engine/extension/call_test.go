package extension_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func inSpaceOne() extension.CallContext {
	return extension.CallContext{ContextScope: contract.ContextScope{SpaceID: spaceOne, SpaceRoot: "/spaces/one"}}
}

func TestCalls(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		export string
		run    func(t *testing.T, r *rig) error
	}{
		{"action", "action", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			result, err := r.ext.Action(ctx, demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")
			require.Equal(t, "done", result.Value)
			return err
		}},
		{"prepare", "action", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			result, err := r.ext.Prepare(ctx, demoID, "demo.prepare", domain.UserOrigin(), inSpaceOne(), "{}")
			require.Equal(t, "done", result.Value)
			return err
		}},
		{"slot", "slot", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			items, err := r.ext.Slot(ctx, demoID, "new-thread.footer", []extension.CallContext{inSpaceOne()})
			require.Len(t, items, 1)
			return err
		}},
		{"tool", "mcp-call", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			result, err := r.ext.Tool(ctx, demoID, "demo_tool", "{}", "claude", inSpaceOne())
			require.Equal(t, "ok", result.Text)
			return err
		}},
		{"event", "on-event", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			return r.ext.Event(ctx, demoID, "evt-1", "thread.created", "{}", inSpaceOne())
		}},
		{"signal", "on-event", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			return r.ext.Signal(ctx, demoID, "fs.changed", "folder-1", "{}", inSpaceOne())
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)

			require.NoError(t, tt.run(t, r))

			require.Len(t, r.guest.called(tt.export), 1)
		})
	}
}

func TestCalls_Refusals(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		prepare func(t *testing.T, r *rig)
		run     func(r *rig) error
		want    error
	}{
		{"an extension that is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
		}, func(r *rig) error {
			_, err := r.ext.Action(ctx, demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")
			return err
		}, model.ErrUnavailable},
		{"a slot with no context", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, func(r *rig) error {
			_, err := r.ext.Slot(ctx, demoID, "new-thread.footer", nil)
			return err
		}, model.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			require.ErrorIs(t, tt.run(r), tt.want)
		})
	}
}

func TestTool_PendingOutcomeWaitsForCompletion(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	r.turnOn(t)
	waitID := r.ext.Pending(demoID, 1<<40, []byte(`{"Text":"late"}`), "review")
	r.guest.outcome = runtime.ToolOutcomePending{Value: waitID}
	completed, err := json.Marshal(runtime.ToolResult{Text: "settled"})
	require.NoError(t, err)
	require.NoError(t, r.ext.Complete(demoID, waitID, completed))

	result, err := r.ext.Tool(ctx, demoID, "demo_tool", "{}", "claude", inSpaceOne())

	require.NoError(t, err)
	require.Equal(t, "settled", result.Text)
}

func TestAction_KeysTheCallByTheFolderTheExtensionOwns(t *testing.T) {
	tests := []struct {
		name   string
		folder string
		want   string
	}{
		{"an owned folder", "folder-1", "worktree-a"},
		{"a folder the extension does not own", "folder-9", ""},
		{"no folder", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			call := inSpaceOne()
			call.FolderID = tt.folder

			_, err := r.ext.Action(t.Context(), demoID, "demo.act", domain.UserOrigin(), call, "{}")

			require.NoError(t, err)
			calls := r.guest.called("action")
			require.Len(t, calls, 1)
			built, isContext := calls[0].args[1].(runtime.Context)
			require.True(t, isContext)
			if tt.want == "" {
				require.Nil(t, built.FolderKey)
				return
			}
			require.Equal(t, tt.want, *built.FolderKey)
		})
	}
}
