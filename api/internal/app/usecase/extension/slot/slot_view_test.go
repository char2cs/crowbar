package slot_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/app/model"
	extensionslot "github.com/char2cs/crowbar/api/internal/app/usecase/extension/slot"
	engine "github.com/char2cs/crowbar/api/internal/engine/extension"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestSlotsCarryFieldKindAndOptions(t *testing.T) {
	t.Parallel()
	icon := "git"
	action := "branches"
	on := true
	tests := []struct {
		name  string
		field engine.Field
		want  model.SlotFieldView
	}{
		{
			name:  "toggle default",
			field: engine.Field{Id: "f", Kind: engine.FieldKindToggle{Value: true}},
			want:  model.SlotFieldView{ID: "f", Kind: "toggle", Toggle: &on},
		},
		{
			name: "select fixed",
			field: engine.Field{Id: "f", Kind: engine.FieldKindSelect{
				Value: engine.OptionsSourceFixed{Value: []engine.Choice{{Value: "a", Label: "A", Icon: &icon, Enabled: true}}},
			}},
			want: model.SlotFieldView{ID: "f", Kind: "select", Options: []model.SlotChoiceView{{Value: "a", Label: "A", Icon: &icon, Enabled: true}}},
		},
		{
			name: "multiselect from action",
			field: engine.Field{Id: "f", Kind: engine.FieldKindMultiselect{
				Value: engine.OptionsSourceFromAction{Value: action},
			}},
			want: model.SlotFieldView{ID: "f", Kind: "multiselect", OptionsAction: &action},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			footer := wittypes.Footer{Fields: []engine.Field{tc.field}}
			puller := &fakePuller{answers: []slot.Contribution{{Extension: "git", Status: slot.StatusReady, Footer: footer}}}

			views, err := extensionslot.New(puller).Slots(context.Background(), "s1", "", "new-thread.footer", "new")

			require.NoError(t, err)
			assert.Equal(t, []model.SlotFieldView{tc.want}, views[0].Footer.Fields)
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
		want   model.SlotView
	}{
		{
			name:   "ready",
			answer: slot.Contribution{Extension: "git", Status: slot.StatusReady, Footer: footer},
			want: model.SlotView{Extension: "git", Status: "ready", Footer: &model.SlotFooterView{
				Submit: "create",
				Fields: []model.SlotFieldView{{ID: "b", Label: "Branch", Kind: "text", Required: true, Placeholder: &hint, ShowIf: &model.SlotShowIfView{Field: "k", Value: "v"}}},
			}},
		},
		{name: "timed out", answer: slot.Contribution{Extension: "git", Status: slot.StatusTimedOut, Footer: footer}, want: model.SlotView{Extension: "git", Status: "timed-out"}},
		{name: "failed", answer: slot.Contribution{Extension: "git", Status: slot.StatusFailed}, want: model.SlotView{Extension: "git", Status: "failed"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			puller := &fakePuller{answers: []slot.Contribution{tc.answer}}

			views, err := extensionslot.New(puller).Slots(context.Background(), "s1", "", "new-thread.footer", "import")

			require.NoError(t, err)
			assert.Equal(t, []model.SlotView{tc.want}, views)
		})
	}
}
