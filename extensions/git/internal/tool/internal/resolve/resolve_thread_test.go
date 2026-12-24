package resolve_test

import (
	"errors"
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

func TestResolveClosesTheThread(t *testing.T) {
	built := newRig()
	equal(t, "Resolved review thread t5.", built.text(t, invoke.NameResolve, `{"threadId":"t5"}`))
	equal(t, []string{"t5"}, built.threads.resolved)
	equal(t, "worktree", built.threads.owner)
}

func TestResolveFailure(t *testing.T) {
	built := newRig()
	built.threads.writeErr = errPort
	failure := built.failure(t, invoke.NameResolve, `{"threadId":"t5"}`)
	equal(t, problem.KindFailed, failure.Kind)
	contains(t, failure.Message, "agenttools: resolve_review_thread: port down")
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

func worktreeCall() invocation.Call {
	return invocation.Call{
		FolderKey:   "folder",
		OwnedFolder: "worktree",
		ThreadID:    "chat-1",
		Origin:      invocation.Origin{Kind: invocation.OriginAgent, Name: "claude"},
	}
}

type pendingCall struct {
	timeoutMS uint64
	onTimeout answer.ToolResult
	topic     string
}
