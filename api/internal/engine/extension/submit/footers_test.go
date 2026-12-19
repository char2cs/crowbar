package submit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

var _ newthread.PullFooters = submit.NewFooters(nil)

func TestFootersFooter(t *testing.T) {
	branch := "main"
	footer := runtime.SlotItemFooter{Value: runtime.Footer{
		Submit: "demo.new-thread",
		Fields: []runtime.Field{{Id: "branch", Default: &branch}, {Id: "name"}},
	}}
	tests := []struct {
		name  string
		items [][]runtime.SlotItem
		want  domain.PullAnswer
	}{
		{
			name:  "a footer carries its submit action and field defaults",
			items: [][]runtime.SlotItem{{footer}},
			want: domain.PullAnswer{
				Submit: "demo.new-thread",
				Fields: []domain.PullField{{ID: "branch", Default: &branch}, {ID: "name"}},
			},
		},
		{name: "no footer item answers nothing", items: [][]runtime.SlotItem{{}}, want: domain.PullAnswer{}},
		{name: "no batch answers nothing", want: domain.PullAnswer{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := newHost()
			host.items = tt.items

			got, err := submit.NewFooters(host).Footer(t.Context(), domain.PullInput{Ext: "demo", Space: "space-1", Folder: "folder-1"})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			require.Len(t, host.slots, 1)
			assert.Equal(t, "new-thread.footer", host.slots[0].surface)
			assert.Equal(t, []model.Param{{Name: "mode", Value: "new"}}, host.slots[0].calls[0].Params)
		})
	}
}

func TestFootersFooter_RefusesAFailingSlotCall(t *testing.T) {
	host := newHost()
	host.scopeFail = assert.AnError

	_, err := submit.NewFooters(host).Footer(t.Context(), domain.PullInput{Ext: "demo", Space: "space-1"})

	require.ErrorIs(t, err, assert.AnError)
}
