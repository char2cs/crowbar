package extension_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestSlotsShowFooterOnlyWhenReady(t *testing.T) {
	t.Parallel()
	hint := "branch"
	footer := runtime.Footer{Submit: "create"}
	footer.Fields = slices.Grow(footer.Fields, 1)[:1]
	footer.Fields[0].Id = "b"
	footer.Fields[0].Label = "Branch"
	footer.Fields[0].Required = true
	footer.Fields[0].Placeholder = &hint
	footer.Fields[0].ShowIf = &runtime.Tuple2[string, string]{F0: "k", F1: "v"}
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
				Fields: []model.SlotFieldView{{ID: "b", Label: "Branch", Required: true, Placeholder: &hint, ShowIf: &model.SlotShowIfView{Field: "k", Value: "v"}}},
			}},
		},
		{name: "timed out", answer: slot.Contribution{Extension: "git", Status: slot.StatusTimedOut, Footer: footer}, want: model.SlotView{Extension: "git", Status: "timed-out"}},
		{name: "failed", answer: slot.Contribution{Extension: "git", Status: slot.StatusFailed}, want: model.SlotView{Extension: "git", Status: "failed"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			puller := &fakePuller{answers: []slot.Contribution{tc.answer}}

			views, err := extension.NewSlots(puller).Slots(context.Background(), "s1", "", "new-thread.footer", "import")

			require.NoError(t, err)
			assert.Equal(t, []model.SlotView{tc.want}, views)
		})
	}
}
