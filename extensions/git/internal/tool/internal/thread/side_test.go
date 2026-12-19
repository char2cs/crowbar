package thread_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

func TestRejectionPointsAtTheOtherSide(t *testing.T) {
	tests := []struct {
		name string
		file filescope.FileOutline
		side string
		want string
	}{
		{"right asked, left changed", filescope.FileOutline{Path: "a.go", Hunks: []filescope.Hunk{{OldStart: 2, OldLines: 1}}}, "right", `Re-anchor with side="left".`},
		{"left asked, right changed", filescope.FileOutline{Path: "a.go", Hunks: []filescope.Hunk{{NewStart: 2, NewLines: 1}}}, "left", `Re-anchor with side="right".`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(tc.file)
			contains(t, built.failure(t, invoke.NamePost, postArgsFor("a.go", 1, 1, tc.side, "b")).Message, tc.want)
		})
	}
}

func outlineRig(files ...filescope.FileOutline) *rig {
	built := newRig()
	built.scopes.scope.Outline = files
	built.threads.stored = thread.Thread{ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: thread.SideRight}
	return built
}

func contains(
	t *testing.T,
	got string,
	want string,
) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Fatalf("want %q inside %q", want, got)
	}
}

func postArgsFor(
	path string,
	start int,
	end int,
	side string,
	body string,
) string {
	return fmt.Sprintf(`{"filePath":%q,"startLine":%d,"endLine":%d,"side":%q,"body":%q}`, path, start, end, side, body)
}

type rig struct {
	threads *fakeThreads
	scopes  *fakeScopes
	pending *fakePending
	router  *guest.Router
}

func (r *rig) call(
	name string,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	return r.router.Tool(name, worktreeCall(), args)
}

func (r *rig) text(
	t *testing.T,
	name string,
	args string,
) string {
	t.Helper()
	outcome, err := r.call(name, args)
	if err != nil {
		t.Fatalf("%s: unexpected error: %v", name, err)
	}
	if outcome.WaitID != "" {
		t.Fatalf("%s: unexpected wait id %q", name, outcome.WaitID)
	}
	return outcome.Result.Text
}

func (r *rig) failure(
	t *testing.T,
	name string,
	args string,
) problem.Error {
	t.Helper()
	_, err := r.call(name, args)
	if err == nil {
		t.Fatalf("%s: expected an error", name)
	}
	return problem.AsError(err)
}

func worktreeCall() invocation.Call {
	return invocation.Call{
		FolderKey:   "folder",
		OwnedFolder: "worktree",
		ThreadID:    "chat-1",
		Origin:      invocation.Origin{Kind: invocation.OriginAgent, Name: "claude"},
	}
}
