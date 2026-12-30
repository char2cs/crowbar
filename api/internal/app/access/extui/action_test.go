package extui_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/app/model/followupview"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func needsApprovalError() error {
	denied := problem.New(problem.Forbidden, "denied")
	needs := fmt.Errorf("run git: %w", problem.New(problem.NeedsApproval, "grant missing"))
	return errors.Join(denied, needs)
}

type actionCase struct {
	name       string
	req        extuiview.ActionRequest
	off        []domainextension.ID
	actionErr  error
	wantErr    string
	wantCode   problem.Code
	wantOwner  string
	wantOrigin event.Origin
	wantCalls  int
}

func TestAction(t *testing.T) {
	pageOfGit := extuiview.Caller{Kind: extuiview.CallerPage, Page: gitID}
	direct := extuiview.Caller{Kind: extuiview.CallerDirect}
	cases := []actionCase{
		{
			name:       "page call runs with page origin",
			req:        extuiview.ActionRequest{Extension: gitID, Action: "git.status", Values: "{}", Caller: pageOfGit},
			wantOrigin: mustOrigin(t, event.OriginKindPage, "git"),
			wantCalls:  1,
		},
		{
			name:       "direct call runs as the user",
			req:        extuiview.ActionRequest{Extension: gitID, Action: "git.status", Caller: direct},
			wantOrigin: event.UserOrigin(),
			wantCalls:  1,
		},
		{
			name:       "direct call reaches any extension",
			req:        extuiview.ActionRequest{Extension: otherID, Action: "notes.open", Caller: direct},
			wantOrigin: event.UserOrigin(),
			wantCalls:  1,
		},
		{
			name:     "page may not call another extension",
			req:      extuiview.ActionRequest{Extension: otherID, Action: "notes.open", Caller: pageOfGit},
			wantErr:  "may not call",
			wantCode: problem.Forbidden,
		},
		{
			name:     "unknown caller kind",
			req:      extuiview.ActionRequest{Extension: gitID, Action: "git.status", Caller: extuiview.Caller{Kind: "agent"}},
			wantErr:  "not page or direct",
			wantCode: problem.InvalidArgument,
		},
		{
			name:     "refused when off",
			req:      extuiview.ActionRequest{Extension: gitID, Action: "git.status", Caller: pageOfGit},
			off:      []domainextension.ID{gitID},
			wantErr:  "Git is off",
			wantCode: problem.Unavailable,
		},
		{
			name:      "needs approval maps to the Settings message",
			req:       extuiview.ActionRequest{Extension: gitID, Action: "git.status", Caller: pageOfGit},
			actionErr: needsApprovalError(),
			wantErr:   "Git needs approval in Settings › Extensions",
			wantCode:  problem.NeedsApproval,
			wantOwner: "git",
			wantCalls: 1,
		},
		{
			name:      "other failures are wrapped",
			req:       extuiview.ActionRequest{Extension: gitID, Action: "git.status", Caller: pageOfGit},
			actionErr: errBoom,
			wantErr:   "action git.status of git: boom",
			wantCode:  problem.Internal,
			wantCalls: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { runActionCase(t, tc) })
	}
}

func runActionCase(
	t *testing.T,
	tc actionCase,
) {
	t.Helper()
	r := newRig(t, tc.off...)
	r.actions.err = tc.actionErr
	result, err := r.access.Action(t.Context(), tc.req)
	require.Len(t, r.actions.calls, tc.wantCalls)
	if tc.wantErr != "" {
		requireProblem(t, err, tc.wantErr, tc.wantCode)
		assert.Equal(t, tc.wantOwner, problem.Of(err).Extension)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, `{"ok":true}`, result.Value)
	assert.Equal(t, tc.wantOrigin, r.actions.calls[0].origin)
	assert.Equal(t, tc.req.Action, r.actions.calls[0].action)
	assert.Equal(t, tc.req.Values, r.actions.calls[0].values)
}

func TestActionResolvesTheSpace(t *testing.T) {
	r := newRig(t)
	req := extuiview.ActionRequest{
		Extension: gitID,
		Action:    "git.status",
		Caller:    extuiview.Caller{Kind: extuiview.CallerDirect},
		SpaceID:   "s1",
		FolderID:  "f1",
		ThreadID:  "t1",
	}
	_, err := r.access.Action(t.Context(), req)
	require.NoError(t, err)
	sent := r.actions.calls[0].call
	assert.Equal(t, "s1", sent.SpaceID)
	assert.Equal(t, "/work/s1", sent.SpaceRoot)
	assert.Equal(t, "f1", sent.FolderID)
	assert.Equal(t, thread.ID("t1"), sent.ThreadID)
}

func TestActionCarriesTheRequestTraceToTheCall(t *testing.T) {
	r := newRig(t)
	req := extuiview.ActionRequest{
		Extension: gitID,
		Action:    "git.status",
		Caller:    extuiview.Caller{Kind: extuiview.CallerDirect},
	}
	ctx := trace.WithID(t.Context(), "trace-9")

	_, err := r.access.Action(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, trace.ID("trace-9"), r.actions.calls[0].call.TraceID)
}

func TestActionKeysTheCallByTheFolderTheExtensionOwns(t *testing.T) {
	tests := []struct {
		name   string
		folder string
		want   shape.FolderKey
	}{
		{"an owned folder", "owned", "worktree-a"},
		{"a folder of another extension", "foreign", ""},
		{"a user folder", "user", ""},
		{"an unknown folder", "missing", ""},
		{"no folder", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			req := extuiview.ActionRequest{Extension: gitID, Action: "git.status", Caller: extuiview.Caller{Kind: extuiview.CallerDirect}, SpaceID: "s1", FolderID: tt.folder}
			_, err := r.access.Action(t.Context(), req)
			require.NoError(t, err)
			assert.Equal(t, tt.want, r.actions.calls[0].call.FolderKey)
		})
	}
}

func TestActionRunsInTheCheckoutOfTheFolder(t *testing.T) {
	tests := []struct {
		name   string
		folder string
		want   string
	}{
		{"an owned folder", "owned", "/work/worktree-a"},
		{"a folder of another extension", "foreign", "/work/worktree-a"},
		{"a user folder", "user", "/work/worktree-a"},
		{"an unknown folder", "missing", ""},
		{"no folder", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			req := extuiview.ActionRequest{Extension: gitID, Action: "git.diff", Caller: extuiview.Caller{Kind: extuiview.CallerDirect}, SpaceID: "s1", FolderID: tt.folder}
			_, err := r.access.Action(t.Context(), req)
			require.NoError(t, err)
			assert.Equal(t, tt.want, r.actions.calls[0].call.Cwd)
		})
	}
}

func placedLayout() placedFolders {
	repo := folder.Restore(folder.Folder{ID: "repo", Space: "s1", Path: "/src"}, folder.ExtensionOwner(gitID), "")
	repo.OwnerKey = "repo-key"
	tree := folder.Restore(folder.Folder{ID: "wt", Space: "s1", Parent: "repo", Path: "/work/wt"}, folder.ExtensionOwner(gitID), "")
	tree.OwnerKey = "wt-key"
	notes := folder.Restore(folder.Folder{ID: "notes", Space: "s1", Parent: "wt"}, folder.UserOwner(), "")
	loose := folder.Restore(folder.Folder{ID: "loose", Space: "s1"}, folder.UserOwner(), "")
	return placedFolders{
		held: map[string]folder.Folder{"repo": repo, "wt": tree, "notes": notes, "loose": loose},
		threads: map[thread.ID]folder.Placement{
			"in-wt":    {Folder: "wt"},
			"in-notes": {Folder: "notes"},
			"child":    {Folder: "notes", ParentThread: "in-notes"},
			"in-loose": {Folder: "loose"},
			"at-space": {},
		},
		read: &[]string{},
	}
}

func TestActionPlacesACallByItsThread(t *testing.T) {
	tests := []struct {
		name   string
		thread string
		folder string
		wantID string
		key    shape.FolderKey
		owned  shape.FolderKey
		cwd    string
	}{
		{name: "a thread in a worktree", thread: "in-wt", wantID: "wt", key: "wt-key", owned: "wt-key", cwd: "/work/wt"},
		{name: "a thread in a user folder inside it", thread: "in-notes", wantID: "notes", owned: "wt-key", cwd: "/work/wt"},
		{name: "a thread under a thread", thread: "child", wantID: "notes", owned: "wt-key", cwd: "/work/wt"},
		{name: "a thread in a folder outside any checkout", thread: "in-loose", wantID: "loose"},
		{name: "a thread at Space level", thread: "at-space"},
		{name: "an unknown thread", thread: "gone"},
		{name: "a named folder is kept", thread: "in-wt", folder: "repo", wantID: "repo", key: "repo-key", owned: "repo-key", cwd: "/src"},
		{name: "a named user folder", folder: "notes", wantID: "notes", owned: "wt-key", cwd: "/work/wt"},
		{name: "an unknown named folder", thread: "in-wt", folder: "missing", wantID: "missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			access := extui.New(r.bundles, r.actions, fakePresence{}, fakeSpaces{}, placedLayout(), r.holds)
			req := extuiview.ActionRequest{Extension: gitID, Action: "git.diff", Caller: extuiview.Caller{Kind: extuiview.CallerDirect}, SpaceID: "s1", ThreadID: tt.thread, FolderID: tt.folder}

			_, err := access.Action(t.Context(), req)

			require.NoError(t, err)
			require.Len(t, r.actions.calls, 1)
			sent := r.actions.calls[0].call
			assert.Equal(t, tt.wantID, sent.FolderID)
			assert.Equal(t, tt.key, sent.FolderKey)
			assert.Equal(t, tt.owned, sent.OwnedFolder)
			assert.Equal(t, tt.cwd, sent.Cwd)
		})
	}
}

func TestActionReadsOnlyTheFoldersAboveTheThread(t *testing.T) {
	r := newRig(t)
	layout := placedLayout()
	access := extui.New(r.bundles, r.actions, fakePresence{}, fakeSpaces{}, layout, r.holds)
	req := extuiview.ActionRequest{Extension: gitID, Action: "git.diff", Caller: extuiview.Caller{Kind: extuiview.CallerDirect}, SpaceID: "s1", ThreadID: "in-notes"}

	_, err := access.Action(t.Context(), req)

	require.NoError(t, err)
	assert.Equal(t, []string{"notes", "wt", "repo"}, *layout.read)
}

func TestActionPlacementFailure(t *testing.T) {
	r := newRig(t)
	layout := placedLayout()
	layout.threadErr = errBoom
	access := extui.New(r.bundles, r.actions, fakePresence{}, fakeSpaces{}, layout, r.holds)
	req := extuiview.ActionRequest{Extension: gitID, Action: "git.diff", Caller: extuiview.Caller{Kind: extuiview.CallerDirect}, SpaceID: "s1", ThreadID: "in-wt"}

	_, err := access.Action(t.Context(), req)

	require.ErrorIs(t, err, errBoom)
	assert.Empty(t, r.actions.calls)
}

func TestActionFolderFailure(t *testing.T) {
	r := newRig(t)
	failing := extui.New(r.bundles, r.actions, fakePresence{}, fakeSpaces{}, fakeFolders{err: errBoom}, r.holds)
	req := extuiview.ActionRequest{Extension: gitID, Action: "git.status", Caller: extuiview.Caller{Kind: extuiview.CallerDirect}, SpaceID: "s1", FolderID: "owned"}
	_, err := failing.Action(t.Context(), req)
	require.ErrorIs(t, err, errBoom)
	assert.Empty(t, r.actions.calls)
}

func TestActionHandsTheConsentToTheCall(t *testing.T) {
	discard := consent.DiscardWorkAtRisk
	tests := []struct {
		name    string
		consent *consent.DeleteConsent
	}{
		{name: "absent means none"},
		{name: "discard reaches ctx.consent", consent: &discard},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			req := extuiview.ActionRequest{Extension: gitID, Action: "git.discard-done", Caller: extuiview.Caller{Kind: extuiview.CallerDirect}, Consent: tt.consent}
			_, err := r.access.Action(t.Context(), req)
			require.NoError(t, err)
			assert.Equal(t, tt.consent, r.actions.calls[0].call.Consent)
		})
	}
}

func TestActionSpaceFailure(t *testing.T) {
	r := newRig(t)
	failing := extui.New(r.bundles, r.actions, fakePresence{}, fakeSpaces{err: errBoom}, fakeFolders{}, r.holds)
	req := extuiview.ActionRequest{
		Extension: gitID,
		Action:    "git.status",
		Caller:    extuiview.Caller{Kind: extuiview.CallerDirect},
		SpaceID:   "s1",
	}
	_, err := failing.Action(t.Context(), req)
	require.ErrorIs(t, err, errBoom)
	assert.Empty(t, r.actions.calls)
}

func mustOrigin(
	t *testing.T,
	kind string,
	name string,
) event.Origin {
	t.Helper()
	origin, err := event.NewOrigin(kind, name)
	require.NoError(t, err)
	return origin
}

func TestActionStoresAHeldActionOfADirectCaller(t *testing.T) {
	keep, discard := consent.KeepWorkAtRisk, consent.DiscardWorkAtRisk
	direct := extuiview.Caller{Kind: extuiview.CallerDirect}
	base := extuiview.ActionRequest{Extension: gitID, Action: "git.discard", Values: `{"a":1}`, Caller: direct, SpaceID: "s1", FolderID: "f1", OperationID: "op-1"}
	tests := []heldCase{
		{
			name: "consent absent means keep and resume follows it",
			want: []call.HoldRequest{{ID: "op-1", Action: "git.discard", Space: "s1", Folder: "f1", Values: []byte(`{"a":1}`), Consent: keep, ResumeConsent: keep}},
		},
		{
			name: "resume consent is stored apart",
			edit: func(req *extuiview.ActionRequest) { req.Consent, req.ResumeConsent = &discard, &keep },
			want: []call.HoldRequest{{ID: "op-1", Action: "git.discard", Space: "s1", Folder: "f1", Values: []byte(`{"a":1}`), Consent: discard, ResumeConsent: keep}},
		},
		{
			name: "a page caller runs it as an ordinary action", edit: func(req *extuiview.ActionRequest) {
				req.Caller = extuiview.Caller{Kind: extuiview.CallerPage, Page: gitID}
			},
			wantRuns: 1,
		},
		{name: "an undeclared action runs as an ordinary action", edit: func(req *extuiview.ActionRequest) { req.Action = "git.status" }, wantRuns: 1},
		{
			name: "no folder", edit: func(req *extuiview.ActionRequest) { req.FolderID = "" },
			wantErr: "folderId and spaceId are required", wantCode: problem.InvalidArgument,
		},
		{
			name: "no space", edit: func(req *extuiview.ActionRequest) { req.SpaceID = "" },
			wantErr: "folderId and spaceId are required", wantCode: problem.InvalidArgument,
		},
		{
			name: "a refusal reaches the caller", holdErr: problem.New(problem.Conflict, "work at risk"),
			want:    []call.HoldRequest{{ID: "op-1", Action: "git.discard", Space: "s1", Folder: "f1", Values: []byte(`{"a":1}`), Consent: keep, ResumeConsent: keep}},
			wantErr: "work at risk", wantCode: problem.Conflict,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.check(t, base) })
	}
}

type heldCase struct {
	name     string
	edit     func(req *extuiview.ActionRequest)
	holdErr  error
	wantErr  string
	wantCode problem.Code
	want     []call.HoldRequest
	wantRuns int
}

func (c heldCase) check(
	t *testing.T,
	base extuiview.ActionRequest,
) {
	t.Helper()
	r := newRig(t)
	r.holds.err = c.holdErr
	req := base
	if c.edit != nil {
		c.edit(&req)
	}

	_, err := r.access.Action(t.Context(), req)

	assert.Equal(t, c.want, r.holds.reqs)
	assert.Len(t, r.actions.calls, c.wantRuns)
	if c.wantErr != "" {
		requireProblem(t, err, c.wantErr, c.wantCode)
		return
	}
	require.NoError(t, err)
}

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
		{
			name: "open-file",
			then: followUp(wittypes.FollowUpOpenFile{Value: ".crowbar/workflows/a/workflow.yaml"}),
			want: &followupview.View{Kind: "open-file", Path: ".crowbar/workflows/a/workflow.yaml"},
		},
		{name: "open-file with an absolute path", then: followUp(wittypes.FollowUpOpenFile{Value: "/etc/passwd"})},
		{name: "open-file climbing out", then: followUp(wittypes.FollowUpOpenFile{Value: "a/../../b"})},
		{name: "open-file climbing and coming back", then: followUp(wittypes.FollowUpOpenFile{Value: "a/../b"})},
		{name: "open-file of the root itself", then: followUp(wittypes.FollowUpOpenFile{Value: "."})},
		{name: "open-file of nothing", then: followUp(wittypes.FollowUpOpenFile{Value: ""})},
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
