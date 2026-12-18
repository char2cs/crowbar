package extui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func followUp(
	f wit.FollowUp,
) *wit.FollowUp {
	return &f
}

func TestActionCarriesTheFollowUp(t *testing.T) {
	tests := []struct {
		name string
		then *wit.FollowUp
		want *model.ActionFollowUp
	}{
		{name: "none", want: nil},
		{
			name: "open-ide-tab",
			then: followUp(wit.FollowUpOpenIdeTab{Value: wit.Tuple2[string, []wit.Tuple2[string, string]]{F0: "git.review", F1: []wit.Tuple2[string, string]{{F0: "branch", F1: "main"}}}}),
			want: &model.ActionFollowUp{Kind: "open-ide-tab", Tab: "git.review", Params: []model.ActionFollowUpParam{{ID: "branch", Value: "main"}}},
		},
		{name: "open-thread", then: followUp(wit.FollowUpOpenThread{Value: "t1"}), want: &model.ActionFollowUp{Kind: "open-thread", Thread: "t1"}},
		{name: "enter-folder", then: followUp(wit.FollowUpEnterFolder{Value: "f1"}), want: &model.ActionFollowUp{Kind: "enter-folder", Folder: "f1"}},
		{name: "reveal-folder", then: followUp(wit.FollowUpRevealFolder{Value: "f2"}), want: &model.ActionFollowUp{Kind: "reveal-folder", Folder: "f2"}},
		{name: "show-panel", then: followUp(wit.FollowUpShowPanel{Value: "git.changes"}), want: &model.ActionFollowUp{Kind: "show-panel", Panel: "git.changes"}},
		{
			name: "open-new-thread",
			then: followUp(wit.FollowUpOpenNewThread{Value: wit.NewThreadOpen{Parent: "repo:/r", Mode: "worktree"}}),
			want: &model.ActionFollowUp{Kind: "open-new-thread", Parent: "repo:/r", Mode: "worktree"},
		},
		{
			name: "attach",
			then: followUp(wit.FollowUpAttach{Value: wit.Tuple2[string, string]{F0: "git.diff", F1: "blob-1"}}),
			want: &model.ActionFollowUp{Kind: "attach", AttachmentType: "git.diff", Blob: "blob-1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.actions.result = wit.ActionResult{Value: `{"ok":true}`, Then: tt.then}
			req := extui.ActionRequest{Extension: gitID, Action: "git.status", Caller: extui.Caller{Kind: extui.CallerDirect}}
			got, err := r.access.Action(t.Context(), req)
			require.NoError(t, err)
			assert.Equal(t, `{"ok":true}`, got.Value)
			assert.Equal(t, tt.want, got.Then)
		})
	}
}
