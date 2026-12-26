package post_test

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

func TestPostStoresTheAgentsFindingOnTheWorktree(t *testing.T) {
	built := outlineRig(filescope.FileOutline{Path: "a.go", Hunks: []filescope.Hunk{{NewStart: 1, NewLines: 5}}})
	built.threads.stored = thread.Thread{ID: "t7", FilePath: "a.go", StartLine: 2, EndLine: 3, Side: thread.SideRight}
	got := built.text(t, invoke.NamePost, `{"filePath":"a.go","startLine":2,"endLine":3,"side":"right","body":"nit","idempotencyKey":"k1"}`)
	equal(t, "Posted review comment t7 on a.go:2-3 (right side).", got)
	equal(t, "worktree", built.threads.owner)
	equal(t, "worktree", built.scopes.owner)
	equal(t, []thread.Posting{{
		Comment:   thread.Comment{Author: "claude", ProviderID: "claude", ChatID: "chat-1", Body: "nit"},
		FilePath:  "a.go",
		StartLine: 2,
		EndLine:   3,
		Side:      thread.SideRight,
	}}, built.threads.posted)
}

func TestPostFailures(t *testing.T) {
	t.Run("scope unavailable", func(t *testing.T) {
		built := outlineRig()
		built.scopes.err = errPort
		failure := built.failure(t, invoke.NamePost, postArgsFor("a.go", 1, 1, "right", "b"))
		equal(t, problem.KindFailed, failure.Kind)
		contains(t, failure.Message, "agenttools: post_review_comment: outline: port down")
	})
	t.Run("write refused", func(t *testing.T) {
		built := outlineRig(filescope.FileOutline{Path: "a.go", Hunks: []filescope.Hunk{{NewStart: 1, NewLines: 5}}})
		built.threads.writeErr = errPort
		failure := built.failure(t, invoke.NamePost, postArgsFor("a.go", 1, 1, "right", "b"))
		equal(t, problem.KindFailed, failure.Kind)
		contains(t, failure.Message, "agenttools: post_review_comment: port down")
	})
}

func outlineRig(files ...filescope.FileOutline) *rig {
	built := newRig()
	built.scopes.scope.Outline = files
	built.threads.stored = thread.Thread{ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: thread.SideRight}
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

func postArgsFor(
	path string,
	start int,
	end int,
	side string,
	body string,
) string {
	return fmt.Sprintf(`{"filePath":%q,"startLine":%d,"endLine":%d,"side":%q,"body":%q}`, path, start, end, side, body)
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
