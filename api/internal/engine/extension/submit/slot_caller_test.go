package submit_test

import (
	"errors"
	"testing"

	extensionslot "github.com/char2cs/crowbar/api/internal/domain/extension/slot"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

var _ slot.Caller = submit.NewSlotCaller(nil)

func TestSlotCallerSlot(t *testing.T) {
	footer := wittypes.SlotItemFooter{Value: wittypes.Footer{Submit: "demo.new-thread"}}
	tests := []struct {
		name      string
		call      extensionslot.Call
		items     [][]wittypes.SlotItem
		wantSpace string
		wantRoot  string
		wantKey   model.FolderKey
		wantMode  string
		wantItems []wittypes.SlotItem
	}{
		{
			name:      "an import call in an owned folder",
			call:      extensionslot.Call{Space: "space-1", Folder: "folder-1", OwnerKey: "worktree-a", Mode: extensionslot.ModeImport},
			wantSpace: "space-1",
			wantRoot:  "/spaces/one",
			wantKey:   "worktree-a",
			wantMode:  "import",
		},
		{
			name:      "a new call at space level returns the first batch",
			call:      extensionslot.Call{Space: "space-2", Mode: extensionslot.ModeNew},
			items:     [][]wittypes.SlotItem{{footer}},
			wantSpace: "space-2",
			wantRoot:  "/spaces/two",
			wantMode:  "new",
			wantItems: []wittypes.SlotItem{footer},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := newHost()
			host.items = tt.items

			got, err := submit.NewSlotCaller(host).Slot(t.Context(), "demo", "new-thread.footer", tt.call)

			require.NoError(t, err)
			assert.Equal(t, tt.wantItems, got)
			require.Len(t, host.slots, 1)
			assert.Equal(t, "new-thread.footer", host.slots[0].surface)
			require.Len(t, host.slots[0].calls, 1)
			built := host.slots[0].calls[0]
			assert.Equal(t, tt.wantSpace, built.SpaceID)
			assert.Equal(t, tt.wantRoot, built.SpaceRoot)
			assert.Equal(t, tt.wantKey, built.FolderKey)
			assert.Equal(t, []model.Param{{Name: "mode", Value: tt.wantMode}}, built.Params)
		})
	}
}

func TestSlotCallerSlot_Refuses(t *testing.T) {
	refused := errors.New("refused")
	tests := []struct {
		name string
		edit func(host *fakeHost)
	}{
		{"an unreadable space", func(host *fakeHost) { host.scopeFail = refused }},
		{"a failing slot call", func(host *fakeHost) { host.slotFail = refused }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := newHost()
			tt.edit(host)

			_, err := submit.NewSlotCaller(host).Slot(t.Context(), "demo", "new-thread.footer", extensionslot.Call{Space: "space-1"})

			require.ErrorIs(t, err, refused)
		})
	}
}
