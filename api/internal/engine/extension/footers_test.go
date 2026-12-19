package extension_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

var _ newthread.PullFooters = (*extension.Footers)(nil)

func TestFootersFooter(t *testing.T) {
	branch := "main"
	footer := wittypes.SlotItemFooter{Value: wittypes.Footer{
		Submit: "demo.new-thread",
		Fields: []wittypes.Field{{Id: "branch", Default: &branch}, {Id: "name"}},
	}}
	tests := []struct {
		name  string
		items []wittypes.SlotItem
		want  domain.PullAnswer
	}{
		{
			name:  "a footer carries its submit action and field defaults",
			items: []wittypes.SlotItem{footer},
			want: domain.PullAnswer{
				Submit: "demo.new-thread",
				Fields: []domain.PullField{{ID: "branch", Default: &branch}, {ID: "name"}},
			},
		},
		{name: "no footer item answers nothing", items: nil, want: domain.PullAnswer{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.items = tt.items

			got, err := extension.NewFooters(extension.NewSlotCaller(r.ext)).Footer(t.Context(), domain.PullInput{Ext: demoID, Space: spaceOne, Folder: "folder-1"})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			calls := r.guest.called("slot")
			require.Len(t, calls, 1)
			assert.Equal(t, "new-thread.footer", calls[0].args[0])
			assert.Contains(t, fmt.Sprintf("%+v", calls[0].args[1]), "F0:mode F1:new")
		})
	}
}
