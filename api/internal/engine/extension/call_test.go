package extension_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	extensionuse "github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	foldericon "github.com/char2cs/crowbar/api/internal/app/usecase/folder/icon"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func inSpaceOne() shape.CallContext {
	return shape.CallContext{ContextScope: contract.ContextScope{SpaceID: spaceOne, SpaceRoot: "/spaces/one"}}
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
			result, err := r.ext.Action(ctx, demoID, "demo.act", origin.User(), inSpaceOne(), "{}")
			require.Equal(t, "done", result.Value)
			return err
		}},
		{"prepare", "action", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			result, err := r.ext.Prepare(ctx, demoID, "demo.prepare", origin.User(), inSpaceOne(), "{}")
			require.Equal(t, "done", result.Value)
			return err
		}},
		{"slot", "slot", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			items, err := r.ext.Slot(ctx, demoID, "new-thread.footer", []shape.CallContext{inSpaceOne()})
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
			_, err := r.ext.Action(ctx, demoID, "demo.act", origin.User(), inSpaceOne(), "{}")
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
	r.guest.outcome = wittypes.ToolOutcomePending{Value: waitID}
	completed, err := json.Marshal(wittypes.ToolResult{Text: "settled"})
	require.NoError(t, err)
	require.NoError(t, r.ext.Complete(demoID, waitID, completed))

	result, err := r.ext.Tool(ctx, demoID, "demo_tool", "{}", "claude", inSpaceOne())

	require.NoError(t, err)
	require.Equal(t, "settled", result.Text)
}

func TestContinuations(t *testing.T) {
	const patient = time.Hour
	tests := []struct {
		name    string
		settle  func(r *rig, waitID string) error
		wantErr error
	}{
		{"completes a parked call", func(
			r *rig,
			waitID string,
		) error {
			return r.ext.Complete(demoID, waitID, []byte(`{}`))
		}, nil},
		{"fails a parked call", func(
			r *rig,
			waitID string,
		) error {
			return r.ext.Fail(demoID, waitID, "gave up")
		}, nil},
		{"refuses to complete another extension's call", func(
			r *rig,
			waitID string,
		) error {
			return r.ext.Complete("other", waitID, []byte(`{}`))
		}, model.ErrInvalid},
		{"refuses to fail an unknown call", func(
			r *rig,
			_ string,
		) error {
			return r.ext.Fail(demoID, "demo/w-999", "gave up")
		}, model.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			waitID := r.ext.Pending(demoID, patient, []byte(`{}`), "review")

			require.ErrorIs(t, tt.settle(r, waitID), tt.wantErr)
		})
	}
}

func TestCrashIsCountedAndTheExtensionKeepsServing(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	require.NoError(t, r.ext.Crash(t.Context(), demoID))

	status, err := r.ext.Status(demoID)
	require.NoError(t, err)
	require.Equal(t, uint64(1), status.Crashes)
	require.True(t, r.ext.On(demoID))
	require.NoError(t, r.callTimes(t, 1))
}

func TestRepeatedCrashesNeverLeaveTheExtensionCrashed(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	for range model.CrashLimit {
		require.NoError(t, r.ext.Crash(t.Context(), demoID))
	}

	require.True(t, r.ext.On(demoID))
}

var (
	_ structure.RenameExtensions = extension.Extension(nil)
	_ structure.RetryExtensions  = extension.Extension(nil)
	_ structure.MoveExtensions   = extension.Extension(nil)
	_ structure.ReadExtensions   = extension.Extension(nil)
	_ structure.CreateExtensions = extension.Extension(nil)
	_ structure.DueExtensions    = extension.Extension(nil)
	_ foldericon.IconExtensions  = extension.Extension(nil)
)

const owningContributions = `  slots: [new-thread.footer]
  folders: { owner: true, rename: demo.rename, icon: demo.icon, remove: demo.remove }
  handlers: [demo.rename, demo.icon, demo.remove]
  actions:
    - { id: demo.retry, surface: row, placement: hover, icon: arrow-clockwise, label: Retry, on: stated, retry: true }
    - { id: demo.discard, surface: row, placement: hover, icon: x, label: Discard, on: stated, hold: true }
`

func owning(
	manifest string,
) string {
	return strings.Replace(manifest, "  slots: [new-thread.footer]\n", owningContributions, 1)
}

func (r *rig) turnOnEdited(
	t *testing.T,
	edit func(manifest string) string,
) {
	t.Helper()
	_, err := r.ext.Install(t.Context(), packageAt(t, demoVersion, edit))
	require.NoError(t, err)
	require.NoError(t, r.ext.Enable(t.Context(), demoID))
}

type folderActionsCase struct {
	name     string
	edit     func(manifest string) string
	rename   string
	icon     string
	retry    string
	declared bool
	held     bool
}

func TestFolderActions(t *testing.T) {
	tests := []folderActionsCase{
		{name: "an owner declaring the folder actions", edit: owning, rename: "demo.rename", icon: "demo.icon", retry: "demo.retry", declared: true, held: true},
		{name: "an extension declaring none", edit: identity},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c folderActionsCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, c.edit)

	rename, renames := r.ext.RenameAction(demoID)
	icon, icons := r.ext.IconAction(demoID)
	retry, retries := r.ext.RetryAction(demoID)

	assert.Equal(t, []string{c.rename, c.icon, c.retry}, []string{rename, icon, retry})
	assert.Equal(t, []bool{c.declared, c.declared, c.declared}, []bool{renames, icons, retries})
	assert.Equal(t, c.held, r.ext.HeldAction(demoID, "demo.discard"))
	assert.False(t, r.ext.HeldAction(demoID, "demo.retry"))
}

func TestSpaces(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
		want int
	}{
		{"an extension enabled while a space is open is activated for it", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.ext.SpaceOpened(spaceOne)
		}, 1},
		{"a closed space is not activated", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.ext.SpaceOpened(spaceOne)
			require.NoError(t, r.ext.SpaceClosed(t.Context(), spaceOne))
		}, 0},
		{"only the spaces still open are activated", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.ext.SpaceOpened(spaceOne)
			r.ext.SpaceOpened(spaceTwo)
			require.NoError(t, r.ext.SpaceClosed(t.Context(), spaceOne))
		}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.install(t)
			tt.run(t, r)

			require.NoError(t, r.ext.Enable(t.Context(), demoID))

			require.Len(t, r.guest.called("on-event"), tt.want)
		})
	}
}

var _ reconcile.RemovedDecorations = extension.Extension(nil)

type closeSpaceCase struct {
	name    string
	space   string
	invalid bool
}

func TestCloseSpace(t *testing.T) {
	tests := []closeSpaceCase{
		{name: "a space", space: spaceOne},
		{name: "an empty space id", invalid: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c closeSpaceCase) check(t *testing.T) {
	err := newRig(t).ext.CloseSpace(t.Context(), c.space)

	if c.invalid {
		require.ErrorIs(t, err, model.ErrInvalid)
		return
	}
	require.NoError(t, err)
}

type deleteTargetCase struct {
	name    string
	space   string
	kind    string
	id      string
	invalid bool
}

func TestDeleteTarget(t *testing.T) {
	tests := []deleteTargetCase{
		{name: "a folder target", space: spaceOne, kind: "folder", id: "folder-1"},
		{name: "a target without an id", space: spaceOne, kind: "folder", invalid: true},
		{name: "an unknown kind", space: spaceOne, kind: "banner", id: "folder-1", invalid: true},
		{name: "an empty space id", kind: "folder", id: "folder-1", invalid: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c deleteTargetCase) check(t *testing.T) {
	err := newRig(t).ext.DeleteTarget(t.Context(), c.space, c.kind, c.id)

	if c.invalid {
		require.ErrorIs(t, err, model.ErrInvalid)
		return
	}
	require.NoError(t, err)
}

func TestReads(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"the catalogue lists no interface when nothing is provided", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.Empty(t, r.ext.Catalogue().Interfaces)
		}},
		{"an extension without tools lists none", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.Empty(t, r.ext.Tools(demoID))
		}},
		{"a space without decorations has an empty snapshot", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			snapshot, err := r.ext.Decorations(ctx, spaceOne)

			require.NoError(t, err)
			require.Empty(t, snapshot.Entries)
		}},
		{"a folder without constraints has no rules", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			rules, err := r.ext.Constraints(ctx, demoID, "folder-1")

			require.NoError(t, err)
			require.Empty(t, rules)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

var _ extensionuse.Source = extension.Extension(nil)

func TestContributionsListAnEnabledExtension(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	snapshot := r.ext.Contributions()

	if assert.Len(t, snapshot.Entries, 1) {
		assert.Equal(t, "Demo", snapshot.Entries[0].Name)
	}
}

func TestContributionsListNothingWhenNothingIsEnabled(t *testing.T) {
	r := newRig(t)
	r.install(t)

	assert.Empty(t, r.ext.Contributions().Entries)
}

func TestCallIn(t *testing.T) {
	tests := []struct {
		name     string
		space    string
		wantRoot string
	}{
		{"a space of the host", spaceOne, "/spaces/one"},
		{"another space of the host", spaceTwo, "/spaces/two"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call, err := newRig(t).ext.CallIn(t.Context(), tt.space)

			require.NoError(t, err)
			assert.Equal(t, tt.space, call.SpaceID)
			assert.Equal(t, tt.wantRoot, call.SpaceRoot)
		})
	}
}

func TestAdvance_CountsRevisionsPerSpace(t *testing.T) {
	r := newRig(t)

	first := r.ext.Advance(spaceOne)
	second := r.ext.Advance(spaceOne)
	other := r.ext.Advance(spaceTwo)

	assert.Equal(t, []uint64{1, 2, 1}, []uint64{first, second, other})
}
