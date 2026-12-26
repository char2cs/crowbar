package scope_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/thread"
)

const legend = "Changed line ranges follow each file, indented: right is this branch, " +
	"left the base revision, both ends inclusive. post_review_comment needs its whole anchor " +
	"inside ONE range, on the side it names.\n"

func changedFiles(count int) (
	scope filescope.Scope,
) {
	scope = filescope.Scope{Base: "origin/main"}
	for index := range count {
		path := fmt.Sprintf("f%03d.go", index)
		scope.Files = append(scope.Files, filescope.ScopeFile{Path: path, Status: "M", Additions: 1, Deletions: 1})
		scope.Outline = append(scope.Outline, filescope.FileOutline{
			Path:  path,
			Hunks: []filescope.Hunk{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1}},
		})
	}
	return scope
}

func TestScopeListsFilesWithTheirRanges(t *testing.T) {
	built := newRig()
	built.scopes.scope = filescope.Scope{
		Base: "origin/main",
		Files: []filescope.ScopeFile{
			{Path: "a.go", Status: "M", Additions: 3, Deletions: 1},
			{Path: "new.go", OldPath: "old.go", Status: "R", Additions: 2},
			{Path: "logo.png", Status: "A"},
		},
		Outline: []filescope.FileOutline{
			{Path: "a.go", Hunks: []filescope.Hunk{{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 3}}},
			{Path: "new.go", OldPath: "old.go", Hunks: []filescope.Hunk{{NewStart: 5, NewLines: 2}}, IsPartial: true},
		},
	}
	want := "Showing all 3 changed files.\n" +
		"This review covers everything on this branch since origin/main.\n" + legend +
		"status  +adds  -dels  path\n" +
		"M  +3  -1  a.go\n    right 1-3  left 1-2\n" +
		"R  +2  -0  new.go\n    right 5-6  (this file has more hunks than the review's outline collected; ranges past the last one are unknown)\n" +
		"A  +0  -0  logo.png\n    (no changed lines in this diff — this file cannot carry an anchored comment)\n"
	equal(t, want, built.text(t, invoke.NameScope, `{}`))
}

func TestScopeWindowsAndRangeBudget(t *testing.T) {
	tests := []struct {
		name  string
		scope filescope.Scope
		args  string
		want  string
	}{
		{"no files", filescope.Scope{Base: "b"}, `{}`, "This review covers everything on this branch since b.\nNo changed files.\n"},
		{
			"offset past the end",
			changedFiles(2), `{"offset":7}`,
			"No changed files at that offset; there are 2 in total. Call get_review_scope with offset below 2.\nThis review covers everything on this branch since origin/main.\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.scopes.scope = tc.scope
			equal(t, tc.want, built.text(t, invoke.NameScope, tc.args))
		})
	}
}

func TestScopeFailure(t *testing.T) {
	built := newRig()
	built.scopes.err = errPort
	failure := built.failure(t, invoke.NameScope, `{}`)
	equal(t, problem.KindFailed, failure.Kind)
	contains(t, failure.Message, "agenttools: get_review_scope: port down")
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
		History:   built.threads,
		Writer:    built.threads,
		Scopes:    built.scopes,
		Pending:   built.pending,
	})
	built.router = guest.NewRouter(guest.Routes{Tools: service.Tools()})
	return built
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

var errPort = errors.New("port down")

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

type rig struct {
	threads *fakeThreads
	scopes  *fakeScopes
	pending *fakePending
	router  guest.Router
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
	item thread.Thread,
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

func (f *fakeScopes) Scope(
	_ string,
	owner string,
) (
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
