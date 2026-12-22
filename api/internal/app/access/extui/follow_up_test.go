package extui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/app/model/followupview"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func followUp(
	f wittypes.FollowUp,
) *wittypes.FollowUp {
	return &f
}

func TestActionCarriesTheFollowUp(t *testing.T) {
	tests := []struct {
		name string
		then *wittypes.FollowUp
		want *followupview.View
	}{
		{name: "none", want: nil},
		{
			name: "open-ide-tab",
			then: followUp(wittypes.FollowUpOpenIdeTab{Value: witabi.Tuple2[string, []witabi.Tuple2[string, string]]{F0: "git.review", F1: []witabi.Tuple2[string, string]{{F0: "branch", F1: "main"}}}}),
			want: &followupview.View{Kind: "open-ide-tab", Tab: "git.review", Params: []followupview.ParamView{{ID: "branch", Value: "main"}}},
		},
		{name: "open-thread", then: followUp(wittypes.FollowUpOpenThread{Value: "t1"}), want: &followupview.View{Kind: "open-thread", Thread: "t1"}},
		{name: "enter-folder", then: followUp(wittypes.FollowUpEnterFolder{Value: "f1"}), want: &followupview.View{Kind: "enter-folder", Folder: "f1"}},
		{name: "reveal-folder", then: followUp(wittypes.FollowUpRevealFolder{Value: "f2"}), want: &followupview.View{Kind: "reveal-folder", Folder: "f2"}},
		{name: "show-panel", then: followUp(wittypes.FollowUpShowPanel{Value: "git.changes"}), want: &followupview.View{Kind: "show-panel", Panel: "git.changes"}},
		{
			name: "open-new-thread",
			then: followUp(wittypes.FollowUpOpenNewThread{Value: wittypes.NewThreadOpen{Parent: "repo:/r", Mode: "worktree"}}),
			want: &followupview.View{Kind: "open-new-thread", Parent: "repo:/r", Mode: "worktree"},
		},
		{
			name: "attach",
			then: followUp(wittypes.FollowUpAttach{Value: witabi.Tuple2[string, string]{F0: "git.diff", F1: "blob-1"}}),
			want: &followupview.View{Kind: "attach", AttachmentType: "git.diff", Blob: "blob-1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.actions.result = wittypes.ActionResult{Value: `{"ok":true}`, Then: tt.then}
			req := extuiview.ActionRequest{Extension: gitID, Action: "git.status", Caller: extuiview.Caller{Kind: extuiview.CallerDirect}}
			got, err := r.access.Action(t.Context(), req)
			require.NoError(t, err)
			assert.Equal(t, `{"ok":true}`, got.Value)
			assert.Equal(t, tt.want, got.Then)
		})
	}
}
