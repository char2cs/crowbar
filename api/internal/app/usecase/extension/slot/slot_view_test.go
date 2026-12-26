package slot_test

import (
	"context"
	"slices"
	"testing"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/app/model/slotview"
	extensionslot "github.com/char2cs/crowbar/api/internal/app/usecase/extension/slot"
)

func TestSlotsCarryFieldKindAndOptions(t *testing.T) {
	t.Parallel()
	icon := "git"
	action := "branches"
	on := true
	tests := []struct {
		name  string
		field wittypes.Field
		want  slotview.FieldView
	}{
		{
			name:  "toggle default",
			field: wittypes.Field{Id: "f", Kind: wittypes.FieldKindToggle{Value: true}},
			want:  slotview.FieldView{ID: "f", Kind: "toggle", Toggle: &on},
		},
		{
			name: "select fixed",
			field: wittypes.Field{Id: "f", Kind: wittypes.FieldKindSelect{
				Value: wittypes.OptionsSourceFixed{Value: []wittypes.Choice{{Value: "a", Label: "A", Icon: &icon, Enabled: true}}},
			}},
			want: slotview.FieldView{ID: "f", Kind: "select", Options: []slotview.ChoiceView{{Value: "a", Label: "A", Icon: &icon, Enabled: true}}},
		},
		{
			name: "multiselect from action",
			field: wittypes.Field{Id: "f", Kind: wittypes.FieldKindMultiselect{
				Value: wittypes.OptionsSourceFromAction{Value: action},
			}},
			want: slotview.FieldView{ID: "f", Kind: "multiselect", OptionsAction: &action},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			footer := wittypes.Footer{Fields: []wittypes.Field{tc.field}}
			puller := &fakePuller{answers: []slot.Contribution{{Extension: "git", Status: slot.StatusReady, Footer: footer}}}

			views, err := extensionslot.New(puller).Slots(context.Background(), "s1", "", "new-thread.footer", "new")

			require.NoError(t, err)
			assert.Equal(t, []slotview.FieldView{tc.want}, views[0].Footer.Fields)
		})
	}
}

func TestSlotsShowFooterOnlyWhenReady(t *testing.T) {
	t.Parallel()
	hint := "branch"
	footer := wittypes.Footer{Submit: "create"}
	footer.Fields = slices.Grow(footer.Fields, 1)[:1]
	footer.Fields[0].Id = "b"
	footer.Fields[0].Label = "Branch"
	footer.Fields[0].Required = true
	footer.Fields[0].Placeholder = &hint
	footer.Fields[0].ShowIf = &witabi.Tuple2[string, string]{F0: "k", F1: "v"}
	tests := []struct {
		name   string
		answer slot.Contribution
		want   slotview.View
	}{
		{
			name:   "ready",
			answer: slot.Contribution{Extension: "git", Status: slot.StatusReady, Footer: footer},
			want: slotview.View{Extension: "git", Status: "ready", Footer: &slotview.FooterView{
				Submit: "create",
				Fields: []slotview.FieldView{{ID: "b", Label: "Branch", Kind: "text", Required: true, Placeholder: &hint, ShowIf: &slotview.ShowIfView{Field: "k", Value: "v"}}},
			}},
		},
		{name: "timed out", answer: slot.Contribution{Extension: "git", Status: slot.StatusTimedOut, Footer: footer}, want: slotview.View{Extension: "git", Status: "timed-out"}},
		{name: "failed", answer: slot.Contribution{Extension: "git", Status: slot.StatusFailed}, want: slotview.View{Extension: "git", Status: "failed"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			puller := &fakePuller{answers: []slot.Contribution{tc.answer}}

			views, err := extensionslot.New(puller).Slots(context.Background(), "s1", "", "new-thread.footer", "import")

			require.NoError(t, err)
			assert.Equal(t, []slotview.View{tc.want}, views)
		})
	}
}
