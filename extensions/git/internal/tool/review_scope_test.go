package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

type reviewScopeCase struct {
	name    string
	scope   tool.Scope
	scopeEr error
	want    string
	wantErr bool
}

func (tc reviewScopeCase) run(t *testing.T) {
	built := newRig()
	built.scopes.scope = tc.scope
	built.scopes.err = tc.scopeEr
	router := guest.NewRouter(guest.Routes{Actions: tool.New(tool.Deps{Scopes: built.scopes}).Actions()})
	result, err := router.Action(tool.ActionScope, worktreeCall(), "")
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
			scope: tool.Scope{
				Base:    "origin/main",
				Files:   []tool.ScopeFile{{Path: "a.go", Status: "M", Additions: 3, Deletions: 1}},
				Outline: []tool.FileOutline{{Path: "a.go", Hunks: []tool.Hunk{{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 3}}}},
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
