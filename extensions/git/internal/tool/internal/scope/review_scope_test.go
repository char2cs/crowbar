package scope_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type reviewScopeCase struct {
	name    string
	scope   filescope.Scope
	scopeEr error
	want    string
	wantErr bool
}

func (tc reviewScopeCase) run(t *testing.T) {
	built := newRig()
	built.scopes.scope = tc.scope
	built.scopes.err = tc.scopeEr
	router := guest.NewRouter(guest.Routes{Actions: tool.New(port.Deps{Scopes: built.scopes}).Actions()})
	result, err := router.Action(invoke.ActionScope, worktreeCall(), "")
	if (err != nil) != tc.wantErr {
		t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
	}
	if result.Value != tc.want {
		t.Fatalf("value = %s, want %s", result.Value, tc.want)
	}
	if built.scopes.owner != "worktree" {
		t.Fatalf("owner = %q, want worktree", built.scopes.owner)
	}
}

func TestReviewScopeActionReturnsTheScopeAsJSON(t *testing.T) {
	tests := []reviewScopeCase{
		{
			name: "files and outline",
			scope: filescope.Scope{
				Base:    "origin/main",
				Files:   []filescope.ScopeFile{{Path: "a.go", Status: "M", Additions: 3, Deletions: 1}},
				Outline: []filescope.FileOutline{{Path: "a.go", Hunks: []filescope.Hunk{{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 3}}}},
			},
			want: `{"base":"origin/main","files":[{"path":"a.go","oldPath":"","status":"M","additions":3,"deletions":1}],` +
				`"outline":[{"path":"a.go","oldPath":"","hunks":[{"oldStart":1,"oldLines":2,"newStart":1,"newLines":3}],"isPartial":false}]}`,
		},
		{name: "scope failure", scopeEr: errPort, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func worktreeCall() invocation.Call {
	return invocation.Call{
		FolderKey:   "folder",
		OwnedFolder: "worktree",
		ThreadID:    "chat-1",
		Origin:      invocation.Origin{Kind: invocation.OriginAgent, Name: "claude"},
	}
}
