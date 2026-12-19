package extension_test

import (
	"fmt"
	"testing"

	domainslot "github.com/char2cs/crowbar/api/internal/domain/slot"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

var _ slot.Caller = (*extension.SlotCaller)(nil)

type slotCallerCase struct {
	name string
	call domainslot.Call
	want []string
}

func TestSlotCallerSlot(t *testing.T) {
	tests := []slotCallerCase{
		{
			name: "an import call in an owned folder",
			call: domainslot.Call{Space: spaceOne, Folder: "folder-1", OwnerKey: "worktree-a", Mode: domainslot.ModeImport},
			want: []string{"SpaceId:space-1", "SpaceRoot:/spaces/one", "F0:mode F1:import", "Origin:{Value:slot}"},
		},
		{
			name: "a new call at space level",
			call: domainslot.Call{Space: spaceTwo, Mode: domainslot.ModeNew},
			want: []string{"SpaceId:space-2", "SpaceRoot:/spaces/two", "F0:mode F1:new", "FolderKey:<nil>"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c slotCallerCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	items, err := extension.NewSlotCaller(r.ext).Slot(t.Context(), demoID, "new-thread.footer", c.call)

	require.NoError(t, err)
	assert.Empty(t, items)
	calls := r.guest.called("slot")
	require.Len(t, calls, 1)
	assert.Equal(t, "new-thread.footer", calls[0].args[0])
	for _, fragment := range c.want {
		assert.Contains(t, fmt.Sprintf("%+v", calls[0].args[1]), fragment)
	}
}
