package submit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	domainslot "github.com/char2cs/crowbar/api/internal/domain/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

var _ slot.Caller = submit.NewSlotCaller(nil, nil)

func TestSlotCallerSlot(t *testing.T) {
	footer := wittypes.SlotItemFooter{Value: wittypes.Footer{Submit: "demo.new-thread"}}
	tests := []struct {
		name      string
		call      domainslot.Call
		items     [][]wittypes.SlotItem
		wantSpace string
		wantRoot  string
		wantKey   model.FolderKey
		wantMode  string
		wantItems []wittypes.SlotItem
	}{
		{
			name:      "an import call in an owned folder",
			call:      domainslot.Call{Space: "space-1", Folder: "folder-1", OwnerKey: "worktree-a", Mode: domainslot.ModeImport},
			wantSpace: "space-1",
			wantRoot:  "/spaces/one",
			wantKey:   "worktree-a",
			wantMode:  "import",
		},
		{
			name:      "a new call at space level returns the first batch",
			call:      domainslot.Call{Space: "space-2", Mode: domainslot.ModeNew},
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

			got, err := submit.NewSlotCaller(host, host).Slot(t.Context(), "demo", "new-thread.footer", tt.call)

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

			_, err := submit.NewSlotCaller(host, host).Slot(t.Context(), "demo", "new-thread.footer", domainslot.Call{Space: "space-1"})

			require.ErrorIs(t, err, refused)
		})
	}
}

type actionCall struct {
	id     extension.ID
	action string
	origin origin.Origin
	call   scope.ContextCall
	values string
}

type slotCall struct {
	id      extension.ID
	surface string
	calls   []scope.ContextCall
}

type fakeHost struct {
	scopes      map[string]scope.ContextScope
	scopeFail   error
	value       string
	actionFail  error
	items       [][]wittypes.SlotItem
	slotFail    error
	actions     []actionCall
	slots       []slotCall
	scopeLookup []string
}

func (h *fakeHost) CallIn(
	_ context.Context,
	spaceID string,
) (
	call scope.ContextCall,
	err error,
) {
	h.scopeLookup = append(h.scopeLookup, spaceID)
	if h.scopeFail != nil {
		return call, h.scopeFail
	}
	call.ContextScope = h.scopes[spaceID]
	return call, nil
}

func (h *fakeHost) Action(
	_ context.Context,
	id extension.ID,
	action string,
	source origin.Origin,
	call scope.ContextCall,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	h.actions = append(h.actions, actionCall{id: id, action: action, origin: source, call: call, values: values})
	return wittypes.ActionResult{Value: h.value}, h.actionFail
}

func (h *fakeHost) Slot(
	_ context.Context,
	id extension.ID,
	surface string,
	calls []scope.ContextCall,
) (
	items [][]wittypes.SlotItem,
	err error,
) {
	h.slots = append(h.slots, slotCall{id: id, surface: surface, calls: calls})
	return h.items, h.slotFail
}

func newHost() *fakeHost {
	return &fakeHost{scopes: map[string]scope.ContextScope{
		"space-1": {SpaceID: "space-1", SpaceRoot: "/spaces/one"},
		"space-2": {SpaceID: "space-2", SpaceRoot: "/spaces/two"},
	}}
}
