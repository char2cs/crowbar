package filescope_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

func TestOutlineMatchesFilesByEitherNameAndHunkBounds(t *testing.T) {
	file := filescope.FileOutline{
		Path: "new.go", OldPath: "old.go",
		Hunks: []filescope.Hunk{{NewStart: 10, NewLines: 3}, {NewStart: 20, NewLines: 1}},
	}
	tests := []struct {
		name  string
		path  string
		start int
		end   int
		ok    bool
	}{
		{"first line", "new.go", 10, 10, true},
		{"last line", "new.go", 12, 12, true},
		{"past last line", "new.go", 12, 13, false},
		{"before first line", "new.go", 9, 10, false},
		{"second hunk", "new.go", 20, 20, true},
		{"between hunks", "new.go", 13, 19, false},
		{"old path", "old.go", 11, 12, true},
		{"other file", "other.go", 11, 12, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(file)
			_, err := built.call(invoke.NamePost, postArgsFor(tc.path, tc.start, tc.end, "right", "b"))
			equal(t, tc.ok, err == nil)
		})
	}
}

func outlineRig(files ...filescope.FileOutline) *rig {
	built := newRig()
	built.scopes.scope.Outline = files
	built.threads.stored = thread.Thread{ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: thread.SideRight}
	return built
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

func equal(
	t *testing.T,
	want any,
	got any,
) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("want %#v, got %#v", want, got)
	}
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

func newRig() (built *rig) {
	built = &rig{
		threads: &fakeThreads{},
		scopes:  &fakeScopes{},
		pending: &fakePending{id: "git/w-1"},
	}
	service := tool.New(port.Deps{
		BranchOut: fakeBranch{},
		Rename:    fakeBranch{},
		Reader:    built.threads,
		Writer:    built.threads,
		Scopes:    built.scopes,
		Pending:   built.pending,
	})
	built.router = guest.NewRouter(guest.Routes{Tools: service.Tools()})
	return built
}

type fakeThreads struct {
	threads   []thread.Thread
	listErr   error
	owner     string
	posted    []thread.Posting
	replied   []thread.Comment
	repliedTo []string
	resolved  []string
	stored    thread.Thread
	writeErr  error
}

func (f *fakeThreads) List(owner string) (
	threads []thread.Thread,
	err error,
) {
	f.owner = owner
	return f.threads, f.listErr
}

func (f *fakeThreads) Post(
	owner string,
	in thread.Posting,
) (
	thread thread.Thread,
	err error,
) {
	f.owner = owner
	f.posted = append(f.posted, in)
	return f.stored, f.writeErr
}

func (f *fakeThreads) Reply(
	owner string,
	id string,
	in thread.Comment,
) error {
	f.owner = owner
	f.repliedTo = append(f.repliedTo, id)
	f.replied = append(f.replied, in)
	return f.writeErr
}

func (f *fakeThreads) Resolve(
	owner string,
	id string,
) error {
	f.owner = owner
	f.resolved = append(f.resolved, id)
	return f.writeErr
}

type fakeScopes struct {
	scope filescope.Scope
	err   error
	owner string
}

func (f *fakeScopes) Scope(owner string) (
	scope filescope.Scope,
	err error,
) {
	f.owner = owner
	return f.scope, f.err
}

type fakePending struct {
	calls []pendingCall
	id    string
	err   error
}

func (f *fakePending) Pending(
	timeoutMS uint64,
	onTimeout answer.ToolResult,
	topic string,
) (
	waitID string,
	err error,
) {
	f.calls = append(f.calls, pendingCall{timeoutMS: timeoutMS, onTimeout: onTimeout, topic: topic})
	return f.id, f.err
}

func worktreeCall() invocation.Call {
	return invocation.Call{
		FolderKey:   "folder",
		OwnedFolder: "worktree",
		ThreadID:    "chat-1",
		Origin:      invocation.Origin{Kind: invocation.OriginAgent, Name: "claude"},
	}
}

type fakeBranch struct{}

func (fakeBranch) BranchOut(
	_ invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	return answer.ToolOutcome{Result: answer.ToolResult{Text: "out:" + args}}, nil
}

func (fakeBranch) SetBranchName(
	_ invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	return answer.ToolOutcome{Result: answer.ToolResult{Text: "name:" + args}}, nil
}

type pendingCall struct {
	timeoutMS uint64
	onTimeout answer.ToolResult
	topic     string
}
